# L1 模型网关 ASR/TTS/Realtime 协议抽象设计

> 版本：v0.1　|　日期：2026-12-19　|　状态：设计稿（未实现）
> 范围：`cmd/ai-gateway` 的北向接口、南向适配、渠道路由、计量配额与实时会话
> 配套：`architecture.md`（7.1–7.4 分层与能力键）、`api-spec.md`（业务侧协议）、`../delivery/ai-acceptance-plan.md`（A/C 组验收项）、`backend-bootstrap.md`（现有网关实现）

---

## 1. 背景与目标

现状（`services/internal/aigateway`）：仅支持 `openai_chat` 协议，只暴露 `POST /v1/chat/completions`；`registry.Default()` 永远取第一个渠道；`proxy.go` 是无改写透传，没有脱敏、计量、成本与故障切换。这套实现只够跑通聊天，撑不起 F3-01 的语音与实时链路。

本设计的目标：

- 北向稳定：L2 只面对一套 Noopsy 规范化接口，不感知厂商差异。
- 南向可插拔：ASR、TTS、Realtime 各自抽象适配器，新增厂商不改路由与业务代码。
- 流式可控：明确首字节前后的重试边界，避免“半句话换模型”。
- 全程可计量：token、音频毫秒、字符、会话分钟四类单位统一回传。
- 失败可解释：统一错误码与可重试标记，L2 能做降级决策。

非目标（本期不做）：

- 不在 L1 存提示词、做风险判定、写业务库（沿用架构 7.2 禁令）。
- 不做端侧视觉、虚拟人渲染、服务端视频合成。
- 不做跨实例的 Realtime 会话迁移；L1 重启即会话结束。
- 不把 WebRTC 引入 L1；真人咨询 RTC 仍走声网/TRTC，L1 只做 WebSocket。
- 不做音频重采样农场；优先要求厂商支持规范化格式，转码仅作兜底。

---

## 2. 设计原则

1. **北向收敛、南向发散**：北向只增加少量端点与统一事件，南向按 `protocol` 分适配器。
2. **首字节前可切换，首字节后只报错**：流式响应一旦向调用方写出首块，禁止静默换线路。
3. **L1 不认业务语义**：路由只认伞模型名与线路；`X-Tap-Meter` 只是不透明计量标签。
4. **密钥只进不出**：厂商密钥只在 L1 进程内，错误信息与日志必须脱敏。
5. **计量先于优化**：每次调用必须产出用量与成本，缺用量按估算并标记。
6. **超时可预算**：L2 可传剩余预算，L1 不得让单次调用超过预算。

---

## 3. 北向接口（L2 → L1）

北向仅对 L2 开放。S1/S3/S5 等业务终端不得直连 L1，也不得持有网关令牌。

### 3.1 端点

| 方法 | 路径 | 能力 | 请求 | 响应 | 阶段 |
|---|---|---|---|---|---|
| POST | `/v1/chat/completions` | chat | JSON（OpenAI 兼容） | JSON / SSE | 已有，改造 |
| POST | `/v1/audio/transcriptions` | asr | multipart | JSON / SSE | P0 |
| POST | `/v1/audio/speech` | tts | JSON | 二进制流 / SSE | P0 |
| GET | `/v1/realtime` | realtime | WebSocket | 事件流 | P0 |
| GET | `/v1/channels` | ops | — | 脱敏渠道列表 | 已有，扩展 |
| GET | `/v1/usage` | ops | — | 进程内用量快照 | P0 |
| GET | `/healthz` | ops | — | 存活 | 已有 |
| GET | `/readyz` | ops | — | 就绪与分能力渠道数 | 已有，扩展 |

### 3.2 公共请求头

| 头 | 必填 | 说明 |
|---|---|---|
| `Authorization: Bearer <token>` | 是 | 网关令牌，沿用 `LLM_GATEWAY_TOKEN` |
| `X-Request-Id` | 否 | 追踪 ID；缺省由 L1 生成并回显 |
| `X-Tap-Model` | 否 | 伞模型名；与 body `model` 冲突时返回 400 |
| `X-Tap-Tenant` | 是（配额） | 租户标识，仅用于配额与计量归属 |
| `X-Tap-Lane` | 否 | `fast` / `standard` / `economy`，由 L2 决策 |
| `X-Tap-Meter` | 否 | 不透明计量标签，默认等于伞模型名 |
| `X-Tap-Deadline-Ms` | 否 | 本次调用剩余预算（毫秒），L1 取自身超时与预算的较小值 |
| `X-Tap-Idempotency-Key` | 否 | 非流式调用的去重键，24 小时窗口 |

### 3.3 公共响应头

| 头 | 说明 |
|---|---|
| `X-Tap-Channel` | 实际命中的渠道名，便于排障 |
| `X-Tap-Model-Version` | 上游模型版本或快照标识（厂商提供时） |
| `X-Tap-Usage-Unit` | `token` / `audio_ms` / `char` / `session_ms` |
| `X-Tap-Usage-Amount` | 对应单位用量，多单位时用 `X-Tap-Usage` JSON |
| `X-Tap-Cost-CNY` | 本次估算成本，四位小数 |
| `X-Tap-Retry-Count` | 切换次数 |
| `X-Tap-Trace-Id` | 最终追踪 ID |

### 3.4 伞模型名

业务不传真实模型名。约定伞模型名与用途：

| 伞模型名 | 典型能力 | 说明 |
|---|---|---|
| `tap-chat-fast` | chat | 低延迟短对话 |
| `tap-chat-standard` | chat | 主对话 |
| `tap-chat-judge` | chat | 风险复核与摘要 |
| `tap-asr-standard` | asr | 普通话与教育场景 |
| `tap-asr-dialect` | asr | 方言专用线路 |
| `tap-tts-standard` | tts | 通用音色 |
| `tap-tts-emotive` | tts | 情感与多音色 |
| `tap-realtime-natural` | realtime | 低风险自然闲聊 |
| `tap-realtime-risk` | realtime | 需并行转写的受控会话 |

渠道通过配置里的 `umbrella` 数组声明可承接的伞模型名；一个渠道可承接多个。

### 3.5 ASR 北向

`POST /v1/audio/transcriptions`，`multipart/form-data`：

| 字段 | 必填 | 说明 |
|---|---|---|
| `file` | 是 | 音频文件，默认 WAV/MP3/M4A，单次 ≤60 秒 |
| `model` | 是 | 伞模型名，如 `tap-asr-standard` |
| `language` | 否 | `zh-CN` 默认 |
| `prompt` | 否 | 热词或上下文提示，≤500 字 |
| `response_format` | 否 | `json`（默认）/ `verbose_json` / `sse` |
| `stream` | 否 | `true` 时返回 SSE 增量结果 |
| `diarization` | 否 | 固定 `false`，本期不做说话人分离 |

非流式响应：

```json
{
  "text": "最近总是睡不着",
  "language": "zh-CN",
  "duration_ms": 2380,
  "segments": [{"start_ms": 0, "end_ms": 2380, "text": "最近总是睡不着", "confidence": 0.94}],
  "usage": {"audio_ms": 2380, "calls": 1},
  "channel": "xfyun-asr-a",
  "model": "spark-asr-2.0",
  "trace_id": "b7c1..."
}
```

流式（`response_format=sse`）事件：`asr.partial`（可选）、`asr.segment`、`asr.done`、`error`。`asr.partial` 必须带 `stability`（0–1），`asr.done` 必须带 `usage`。

### 3.6 TTS 北向

`POST /v1/audio/speech`，JSON：

| 字段 | 必填 | 说明 |
|---|---|---|
| `model` | 是 | 伞模型名，如 `tap-tts-standard` |
| `input` | 是 | 待合成文本，单次 ≤2000 字 |
| `voice` | 是 | 逻辑音色名，由渠道配置映射到厂商音色 ID |
| `response_format` | 否 | `pcm`（默认）/ `mp3` / `opus` |
| `sample_rate` | 否 | 默认 24000 |
| `speed` | 否 | 0.5–2.0，默认 1.0 |
| `timestamps` | 否 | `true` 时返回时间戳，默认 `true` |
| `stream` | 否 | 默认 `true` |

响应二选一：

- `timestamps=false`：`audio/pcm` 或 `audio/mpeg` 二进制流，头带格式与采样率。
- `timestamps=true` 或 `stream_format=sse`：`text/event-stream`，事件如下。

```
event: speech.audio.delta
id: 1
data: {"seq":1,"audio_format":"pcm_s16le","sample_rate":24000,"channels":1,"offset_ms":0,"duration_ms":40,"data":"<base64>"}

event: speech.timestamps
id: 2
data: {"seq":2,"precision":"word","words":[{"text":"最近","start_ms":0,"end_ms":320},{"text":"总是","start_ms":320,"end_ms":640}]}

event: speech.done
id: 3
data: {"usage":{"tts_chars":12,"audio_ms":2380},"channel":"volc-tts-a","model":"doubao-tts-3.0"}
```

约束：`offset_ms` 是相对整段响应的偏移，不是相对分片；`words` 必须单调递增且不重叠；`precision` 取 `phoneme` / `word` / `char`，用于口型精度降级说明。

### 3.7 Realtime 北向

`GET /v1/realtime` 升级为 WebSocket，鉴权用同一 Bearer 令牌。仅内网可达；如跨网部署，L1 侧加 mTLS。

客户端事件（L2 → L1）：

| 事件 | 说明 |
|---|---|
| `session.update` | 设置指令、音色、音频格式、VAD、模态、转写模式 |
| `input_audio_buffer.append` | 追加 base64 PCM 分片，20–40ms/片 |
| `input_audio_buffer.commit` | 手动提交一轮输入 |
| `input_audio_buffer.clear` | 丢弃未提交音频 |
| `conversation.item.create` | 注入文本或系统消息 |
| `response.create` | 请求模型开始回复 |
| `response.cancel` | 打断当前回复 |
| `session.close` | 正常结束 |
| `ping` | 保活，15 秒一次 |

服务端事件（L1 → L2）：

| 事件 | 关键字段 |
|---|---|
| `session.created` / `session.updated` | `session_id`、`audio_format`、`transcript_mode` |
| `input_audio_buffer.speech_started` / `speech_stopped` | `audio_start_ms`、`audio_end_ms` |
| `conversation.item.input_audio_transcription.delta` / `.completed` | `text`、`stability`、`source`（`vendor` 或 `sidecar`）、`latency_ms` |
| `response.created` | `response_id` |
| `response.audio.delta` | `seq`、`data`、`offset_ms`、`duration_ms`、`audio_format` |
| `response.audio_transcript.delta` / `.done` | `text`、`response_id` |
| `response.audio_timestamps` | `precision`、`words[]` |
| `response.done` | `status`、`usage`、`channel` |
| `error` | `code`、`message`、`retryable`、`stage` |

所有事件统一信封：

```json
{"type":"response.audio.delta","seq":42,"session_id":"rs_...","response_id":"resp_...","at_ms":1234,"data":{}}
```

`seq` 在会话内单调递增；重连后从 `session.created.seq` 重新开始，不做断点续传。

### 3.8 就绪检查

`GET /readyz` 从“渠道数 > 0”升级为分能力检查：

```json
{
  "status": "degraded",
  "checks": {
    "chat": {"status": "ok", "healthy": 2, "total": 3},
    "asr": {"status": "ok", "healthy": 1, "total": 1},
    "tts": {"status": "down", "healthy": 0, "total": 1}
  }
}
```

必需能力列表由 `LLM_REQUIRED_CAPABILITIES` 配置（默认 `chat`）；缺失时返回 503。

---

## 4. 规范化数据模型

### 4.1 音频格式

| 场景 | 格式 | 采样率 | 声道 | 分片 |
|---|---|---|---|---|
| ASR 输入 | `pcm_s16le` | 16000 | 1 | 20–40ms |
| TTS 输出 | `pcm_s16le` | 24000 | 1 | 20–40ms |
| Realtime 输入 | `pcm_s16le` | 16000 | 1 | 20–40ms |
| Realtime 输出 | `pcm_s16le` | 24000 | 1 | 20–40ms |

传输层允许 `mp3` / `opus` 以降低带宽，但时间戳必须与解码后音频对齐。厂商只支持其他采样率时，由适配器声明 `resample=true` 并在用量里记 `transcode=true`，不做静默转换。

### 4.2 时间戳

```json
{"precision":"word","words":[{"text":"今天","start_ms":0,"end_ms":320,"phonemes":[{"text":"j","start_ms":0,"end_ms":80}]}]}
```

- 至少提供 `word` 级；`phoneme` 或拼音级用于虚拟人口型，缺失时 `precision` 降级并记录。
- `start_ms` / `end_ms` 相对整段音频，单位毫秒，禁止负值与倒序。
- 口型验收以 `audio_ms` 与 `start_ms` 的同源时钟为准，偏差 ≤120ms。

### 4.3 用量单位

```json
{"calls":1,"tokens_in":820,"tokens_out":156,"audio_ms":2380,"tts_chars":12,"session_ms":0,"transcode":false,"estimated":false}
```

### 4.4 统一错误码

| code | HTTP | 可重试 | 说明 |
|---|---|---|---|
| `AI_BAD_REQUEST` | 400 | 否 | 参数或格式错误 |
| `AI_UNAUTHENTICATED` | 401 | 否 | 网关令牌缺失或无效 |
| `AI_MODEL_NOT_FOUND` | 404 | 否 | 伞模型名无匹配渠道 |
| `AI_CAPABILITY_UNSUPPORTED` | 400 | 否 | 渠道不支持该能力 |
| `AI_RATE_LIMITED` | 429 | 是 | 上游限流，带 `Retry-After` |
| `AI_QUOTA_EXCEEDED` | 429 | 否 | 租户配额耗尽，L2 应降级或转人工 |
| `AI_TIMEOUT` | 504 | 是 | 首字节前超时 |
| `AI_UPSTREAM_UNAVAILABLE` | 503 | 是 | 连接失败或熔断 |
| `AI_UPSTREAM_ERROR` | 502 | 视情况 | 上游 5xx 或非法响应 |
| `AI_CONTENT_BLOCKED` | 422 | 否 | 上游安全策略拒绝，原样透传分类 |
| `AI_STREAM_ABORTED` | 502 | 是（新请求） | 首字节后中断，禁止自动续写 |
| `AI_SESSION_CLOSED` | 410 | 是（新会话） | Realtime 会话已结束 |
| `AI_BUDGET_EXCEEDED` | 504 | 是 | 超出 `X-Tap-Deadline-Ms` |
| `AI_INTERNAL` | 500 | 是 | 网关内部错误 |

错误响应沿用现有 envelope（`code`/`message`/`data`/`trace_id`/`server_time`），`data` 增加 `retryable`、`stage`、`channel`。

---

## 5. 南向适配器

### 5.1 接口

```go
type Capability string

const (
	CapChat     Capability = "chat"
	CapASR      Capability = "asr"
	CapTTS      Capability = "tts"
	CapRealtime Capability = "realtime"
)

type Adapter interface {
	Protocol() string
	Capabilities() []Capability
}

type ChatAdapter interface {
	Adapter
	Chat(ctx context.Context, ch Channel, req ChatRequest) (ChatResponse, error)
	ChatStream(ctx context.Context, ch Channel, req ChatRequest, sink ChatSink) error
}

type ASRAdapter interface {
	Adapter
	Transcribe(ctx context.Context, ch Channel, req ASRRequest) (ASRResult, error)
	TranscribeStream(ctx context.Context, ch Channel, req ASRRequest, sink ASRSink) error
}

type TTSAdapter interface {
	Adapter
	Synthesize(ctx context.Context, ch Channel, req TTSRequest, sink TTSSink) error
}

type RealtimeAdapter interface {
	Adapter
	Open(ctx context.Context, ch Channel, opts RealtimeOptions) (RealtimeSession, error)
}

type RealtimeSession interface {
	Send(ctx context.Context, ev ClientEvent) error
	Events() <-chan ServerEvent
	Close(code int, reason string) error
}
```

`ChatSink` / `ASRSink` / `TTSSink` 由 handler 实现，负责写 SSE、累计用量、触发首字节标记；适配器不直接写 `http.ResponseWriter`，便于单测与复用。

### 5.2 协议矩阵

| protocol | 能力 | 上游形态 | 认证 | 流式 | 时间戳 | 转写 | 阶段 |
|---|---|---|---|---|---|---|---|
| `openai_chat` | chat | HTTP JSON | Bearer | SSE | — | — | P0（已有） |
| `openai_asr` | asr | HTTP multipart | Bearer | 可选 SSE | 否 | 是 | P0 |
| `openai_tts` | tts | HTTP JSON | Bearer | 二进制/SSE | 视厂商 | — | P0 |
| `openai_realtime` | realtime | WebSocket | Bearer | 全双工 | 视厂商 | 原生 | P0 |
| `xfyun_asr` | asr | WebSocket | HMAC 签名 | 是 | 否 | 是 | P0 |
| `volc_realtime` | realtime | WebSocket | Header 签名 | 全双工 | 视产品 | 原生 | P0 |
| `dashscope_realtime` | realtime | WebSocket | Bearer | 全双工 | 视产品 | 原生 | P0 |
| `zhipu_realtime` | realtime | WebSocket/HTTP | Bearer | 全双工 | 视产品 | 原生 | P1 |
| `minimax_tts` | tts | HTTP/WS | Bearer | 是 | 是 | — | P1 |
| `tencent_asr` / `tencent_tts` | asr/tts | HTTP/WS | 签名 | 视产品 | 视产品 | 是 | P1 |
| `mock` | 全部 | 内存 | 无 | 是 | 是 | 是 | P0（测试） |

产品名与接口细节以厂商官方文档为准；新增适配器只需实现接口并在 `main` 注册，不改路由与 handler。

### 5.3 映射要点

- **openai_chat**：保持现状透传；补 `stream_options.include_usage` 注入、用量解析、首字节计时、取消传播。
- **openai_asr**：multipart 字段名差异在适配器内消化；`verbose_json` 映射到 `segments`；厂商无置信度时置 `confidence=null` 并标记。
- **openai_tts**：文本分句与音色映射在适配器内完成；多分片响应要重排 `offset_ms`；仅在厂商原生返回对齐信息时置 `precision`，否则按字符比例估算并标 `estimated=true`。
- **openai_realtime**：事件名与 OpenAI 对齐；`response.cancel` 必须同时向上游发取消并丢弃后续音频；`input_audio_buffer` 超限时返回 `error` 而非静默截断。
- **xfyun_asr**：HMAC 签名与帧格式在适配器内处理；`partial` 映射为 `asr.partial`；断线重连一次并重放缓冲音频（≤60 秒）。
- **volc_realtime / dashscope_realtime**：会话创建、事件名、音频编码差异全部在适配器内消化；对外只暴露第 3.7 节事件集。

### 5.4 Realtime 并行转写（关键）

风险流水线要求 ≤10 秒出分级，不能依赖“厂商愿意给转写”。设计 `RealtimeOptions.TranscriptMode`：

| 模式 | 行为 |
|---|---|
| `native` | 只用厂商原生转写事件；缺失则报 `AI_CAPABILITY_UNSUPPORTED` |
| `sidecar` | L1 维护输入 PCM 环形缓冲（≤30 秒），并行送 ASR 渠道，事件标 `source=sidecar` |
| `auto` | 渠道声明原生可用则用原生，否则自动旁路；无 ASR 渠道时降级为 `off` |
| `off` | 不产出转写，仅用于内部调试 |

生产默认 `auto`，且 `tap-realtime-risk` 强制要求 `native` 或 `sidecar`。旁路转写与主回复并行，不得阻塞 `response.audio.delta`；旁路延迟超过 3 秒时发 `transcript.degraded=true` 供 L2 告警。

---

## 6. 渠道路由、健康与故障切换

### 6.1 配置结构

沿用 `LLM_CHANNELS` JSON 数组，字段向后兼容：缺省 `protocol=openai_chat`、`capabilities=["chat"]`、`umbrella=[model]`、`weight=100`、`priority=1`。

```json
[
  {
    "name": "ali-qwen-max-a",
    "protocol": "openai_chat",
    "base_url": "https://dashscope.aliyuncs.com/compatible-mode",
    "api_key": "***",
    "model": "qwen-max",
    "umbrella": ["tap-chat-standard", "tap-chat-judge"],
    "weight": 100,
    "priority": 1,
    "limits": {"timeout_seconds": 60, "first_byte_timeout_seconds": 8, "max_concurrency": 50},
    "pricing": {"input_per_1k": 0.0024, "output_per_1k": 0.0096, "currency": "CNY"}
  },
  {
    "name": "xfyun-asr-a",
    "protocol": "xfyun_asr",
    "base_url": "wss://iat-api.xfyun.cn/v2/iat",
    "api_key": "***",
    "model": "spark-asr-2.0",
    "umbrella": ["tap-asr-standard"],
    "audio": {"format": "pcm_s16le", "sample_rate": 16000, "channels": 1},
    "limits": {"timeout_seconds": 30, "max_concurrency": 100},
    "pricing": {"per_audio_minute": 0.02, "currency": "CNY"}
  },
  {
    "name": "volc-tts-a",
    "protocol": "openai_tts",
    "base_url": "https://openspeech.bytedance.com",
    "api_key": "***",
    "model": "doubao-tts-3.0",
    "umbrella": ["tap-tts-standard", "tap-tts-emotive"],
    "voices": {"female-young": "zh_female_...", "male-calm": "zh_male_..."},
    "limits": {"timeout_seconds": 60, "first_byte_timeout_seconds": 5, "max_concurrency": 100},
    "pricing": {"per_1k_chars": 0.05, "currency": "CNY"}
  },
  {
    "name": "volc-realtime-a",
    "protocol": "volc_realtime",
    "base_url": "wss://openspeech.bytedance.com/...",
    "api_key": "***",
    "model": "seed-realtime",
    "umbrella": ["tap-realtime-natural", "tap-realtime-risk"],
    "transcript": "native",
    "limits": {"timeout_seconds": 1800, "idle_timeout_seconds": 90, "max_concurrency": 20},
    "pricing": {"per_session_minute": 0.12, "per_audio_minute": 0.02, "currency": "CNY"}
  }
]
```

### 6.2 选择算法

```text
candidates = channels 满足：
  capability 匹配 且 umbrella 包含请求模型 且 未熔断 且 并发未超限
tier = candidates 中最小 priority
在 tier 内按 weight 加权随机选择
同租户 + 同伞模型可选用 sticky_key（租户 ID）提升厂商侧缓存命中
```

### 6.3 健康与熔断

- 被动健康：按渠道 × 能力统计 30 秒窗口错误率与连续失败数。
- 熔断阈值：连续失败 ≥5 次，或窗口内失败率 ≥50%（样本 ≥10）后打开 15 秒；半开放行 1 个探测请求，成功即闭合。
- 主动探活：chat 可选 `GET {base_url}/models`，30 秒一次；ASR/TTS/Realtime 默认不主动探测，避免产生费用。
- 上游 429 不计入熔断，但计入限流指标并遵循 `Retry-After`。

### 6.4 重试与切换矩阵

| 场景 | 首字节前 | 首字节后 |
|---|---|---|
| chat 非流式 | 换渠道重试，最多 2 次 | — |
| chat 流式 | 首个 token 前可换渠道 | 发 `AI_STREAM_ABORTED`，禁止续写 |
| asr 批量 | 换渠道重试 1 次 | — |
| asr 流式 | 重连 1 次并重放 ≤60 秒缓冲 | 发 `error`，保留已出片段 |
| tts | 首个音频分片前可换渠道 | 发 `AI_STREAM_ABORTED` |
| realtime | 会话建立失败可换渠道 | 不透明迁移，返回 `retryable=true` 要求新建会话 |

重试必须携带同一 `X-Tap-Idempotency-Key`（若有），并计入 `X-Tap-Retry-Count`；已产生上游计费的重试要在用量里累计，不得吞掉成本。

### 6.5 超时与并发

| 参数 | 默认 | 说明 |
|---|---|---|
| 连接超时 | 5s | 建连与 TLS |
| 首字节超时 | chat 8s / tts 5s | 超过即判失败，可切换 |
| ASR 总超时 | 60s | 单次音频上限 |
| TTS 总超时 | 120s | 长文本分段累计 |
| Realtime 就绪 | 5s | 会话创建到 `session.created` |
| Realtime 空闲 | 90s | 无音频与事件则关闭 |
| Realtime 单会话上限 | 30min | 到时发 `session.close` |
| 单渠道并发 | 按配置 | 超限直接换渠道，不排队跨渠道 |

---

## 7. 配额、计量与成本

### 7.1 单位与计量点

| 能力 | 主单位 | 次单位 | 计量点 |
|---|---|---|---|
| chat | token in/out | calls | 上游 usage；缺失则估算并标 `estimated=true` |
| asr | audio_ms | calls | 请求音频时长与实际处理时长取大 |
| tts | tts_chars | audio_ms | 输入字符数与输出音频时长 |
| realtime | session_ms | audio_ms in/out | 会话时长与双向音频时长 |

成本按渠道配置单价计算，保留四位小数；多单位渠道累加。汇率与调价属于配置，不写死代码。

### 7.2 与业务库的关系

- L1 不写业务库，只在内存维护 `tenant × umbrella × day` 计数器，用于**保护性限流**（防跑飞）。
- 权威配额与账单在 L2：L2 依据 `tenant_ai_policy` 决策 `lane` 与是否放行，并读取 L1 回传的用量。
- L2 将用量落 `app.ai_usage_daily`；现有表只有 `tokens_in/tokens_out/cost`，需补音频单位（见 7.4）。
- L1 多实例部署时，内存计数器不共享；P1 引入 Redis 共享计数，本期单实例可接受。

### 7.3 配额执行

- 计数键：`tenant + umbrella + day`；上限来自渠道 `limits.daily_*` 与全局配置。
- 超限返回 `AI_QUOTA_EXCEEDED`，`Retry-After` 指向次日零点；L2 收到后降级到 `economy` 或转人工。
- `X-Tap-Lane=economy` 只允许命中 `priority` 较低或标记 `economy=true` 的渠道；无可用渠道时返回 `AI_QUOTA_EXCEEDED` 而不是静默用高价线路。

### 7.4 建议迁移

```sql
ALTER TABLE app.ai_usage_daily
  ADD COLUMN IF NOT EXISTS audio_ms    bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS tts_chars   bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS realtime_ms bigint NOT NULL DEFAULT 0;
```

命名与现有 `ai_usage_daily` 对齐；迁移编号建议 `0005_ai_usage_units.sql`，由 L2 写入，L1 不执行。

---

## 8. 安全与日志

### 8.1 认证与租户

- 北向只认网关令牌；令牌轮换支持双令牌并行 24 小时。
- `X-Tap-Tenant` 仅用于归属，不参与授权判断；租户业务授权由 L2 完成。
- Realtime 升级请求同样校验令牌与来源网段；默认仅监听内网地址。

### 8.2 密钥

- 厂商密钥只从环境变量读取，只在出站请求头注入。
- 错误信息、日志、`/v1/channels` 均不得回显密钥；`PublicChannel` 只暴露主机名与是否配置。
- 出站请求移除 `Cookie`、原始 `Authorization`，再注入厂商凭证（沿用现有逻辑）。

### 8.3 日志字段

允许：`trace_id`、`tenant_hash`、`umbrella`、`channel`、`protocol`、`capability`、`status`、`error_code`、`latency_ms`、`first_byte_ms`、`usage`、`cost`、`retry_count`、`stage`。

禁止：提示词、对话原文、转写文本、音频字节、密钥、完整上游错误体。上游错误体截断 512 字节并脱敏 URL 参数。

### 8.4 审计

下列事件写结构化日志并计数：渠道切换、熔断打开/闭合、配额超限、转写降级、TTS 时间戳降级、Realtime 非正常关闭。

---

## 9. 代码落位与实施

### 9.1 包结构

```text
services/internal/aigateway/
  proto/            # 规范化类型、接口、错误码（无外部依赖）
  adapter/          # openai_chat / openai_asr / openai_tts / openai_realtime / xfyun_asr / volc_realtime / dashscope / mock
  router.go         # 加权、优先级、健康、熔断
  health.go         # 被动统计与半开探测
  meter.go          # 用量、成本、配额计数
  errors.go         # 错误码映射
  server.go         # 路由与中间件
  chat.go / asr.go / tts.go / realtime.go
  proxy.go          # 保留至 chat.go 完成，随后删除
services/cmd/ai-gateway/main.go  # 注册适配器
```

`Channel` 下沉到 `proto`，`aigateway.Channel` 保留别名以兼容现有测试；`registry.go` 保留配置解析与脱敏视图，选择逻辑迁到 `router.go`。

### 9.2 分阶段

| 阶段 | 内容 | 完成标志 |
|---|---|---|
| P0-1 | proto 类型、配置扩展、router、chat 迁移 | 现有 chat 行为不变，A-01/A-02 单测通过 |
| P0-2 | ASR 批量、TTS SSE、计量与成本 | C-01/C-02/C-04/C-06 可测 |
| P0-3 | Realtime WS、并行转写旁路 | C-08 可测，风险流水线拿到增量转写 |
| P0-4 | 第二家厂商、熔断、配额、就绪分能力 | A-02/A-04/A-06 通过，故障演练完成 |
| P1 | 流式 ASR WS、更多厂商、Redis 共享配额 | 多实例与方言线路就绪 |

### 9.3 测试

- 每个适配器跑同一套 `prototest` 契约用例：正常流、上游 429、上游 5xx、半途断流、超时、取消、非法响应。
- 用 `httptest` 与 `websocket` 假上游，禁止测试直连真实厂商。
- 流式用例断言：首字节时间、事件顺序、`seq` 单调、`offset_ms` 连续、取消后无后续分片。
- 计量用例断言：估算路径标 `estimated=true`；重试成本累计；配额超限返回正确错误码。

---

## 10. 与验收计划的对应

| 验收项 | 本设计对应 |
|---|---|
| A-01 协议适配 | 3.1 端点、5.2 协议矩阵、9.3 契约测试 |
| A-02 路由容错 | 6.2 选择算法、6.3 熔断、6.4 切换矩阵 |
| A-03 密钥隔离 | 8.2 |
| A-04 配额与成本 | 7.1–7.3 |
| A-05 日志最小化 | 8.3 |
| A-06 流式中断 | 3.7 `response.cancel`、6.4、9.3 取消用例 |
| C-02 ASR 时延 | 3.5、6.5 |
| C-04 TTS 首包 | 3.6、6.5 |
| C-06 时间戳 | 4.2、3.6 |
| C-08 全双工与并行转写 | 3.7、5.4 |

---

## 11. 开放问题

1. Realtime 旁路 ASR 的额外成本由哪个能力键承担：计入 `speech.asr` 还是 `multimodal.session.analyze`？
2. 厂商原生时间戳只有词级且无音素时，虚拟人口型是否接受 `precision=word` 的降级？
3. 多实例部署的时间点与 Redis 配额方案，需与部署方案一起定。
4. 是否允许 L1 缓存短时转写用于旁路重放；涉及未成年人语音留存，需合规确认（建议只存内存、≤30 秒、不落盘）。
5. 上游内容安全拒绝时，L1 只透传分类还是补一层统一话术，需要 L2 与产品确认。
