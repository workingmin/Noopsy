// Package aigateway implements the L1 model gateway: channel registry,
// vendor credentials and OpenAI-compatible proxying.
package aigateway

import "time"

const (
	// ProtocolOpenAIChat is the only protocol supported in P1.
	ProtocolOpenAIChat = "openai_chat"
)

// Channel is one upstream model endpoint.
type Channel struct {
	Name           string `json:"name"`
	Protocol       string `json:"protocol"`
	BaseURL        string `json:"base_url"`
	APIKey         string `json:"api_key"`
	Model          string `json:"model"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// Config is the runtime configuration of the gateway process.
type Config struct {
	Env             string
	Addr            string
	Token           string
	Channels        []Channel
	MaxBodyBytes    int64
	ShutdownTimeout time.Duration
}
