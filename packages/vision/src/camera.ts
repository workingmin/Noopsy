export type CameraState =
  | "idle"
  | "requesting"
  | "active"
  | "denied"
  | "unsupported"
  | "error";

export type CameraMetrics = {
  brightness: number;
  motion: number;
  fps: number;
  width: number;
  height: number;
  faces: number | null;
  at: number;
};

type FaceDetectorLike = {
  detect(source: CanvasImageSource): Promise<Array<{ boundingBox: DOMRectReadOnly }>>;
};

type FaceDetectorCtor = new (options?: { fastMode?: boolean; maxDetectedFaces?: number }) => FaceDetectorLike;

const SAMPLE_WIDTH = 64;
const SAMPLE_HEIGHT = 48;
const METRIC_INTERVAL_MS = 400;

export class CameraSession {
  private stream: MediaStream | null = null;
  private animation = 0;
  private canvas = document.createElement("canvas");
  private context = this.canvas.getContext("2d", { willReadFrequently: true });
  private previousFrame: Uint8ClampedArray | null = null;
  private lastMetricAt = 0;
  private frames = 0;
  private fpsStartedAt = 0;
  private faceDetector: FaceDetectorLike | null = null;
  private lastFaces: number | null = null;
  private faceCheckAt = 0;

  state: CameraState = "idle";
  onState?: (state: CameraState) => void;
  onMetrics?: (metrics: CameraMetrics) => void;

  constructor(private readonly video: HTMLVideoElement) {
    this.canvas.width = SAMPLE_WIDTH;
    this.canvas.height = SAMPLE_HEIGHT;
    const ctor = (window as unknown as { FaceDetector?: FaceDetectorCtor }).FaceDetector;
    if (ctor) {
      try {
        this.faceDetector = new ctor({ fastMode: true, maxDetectedFaces: 1 });
      } catch {
        this.faceDetector = null;
      }
    }
  }

  private setState(state: CameraState) {
    this.state = state;
    this.onState?.(state);
  }

  async start(): Promise<void> {
    if (this.state === "active" || this.state === "requesting") return;

    if (!navigator.mediaDevices?.getUserMedia) {
      this.setState("unsupported");
      return;
    }

    this.setState("requesting");
    try {
      this.stream = await navigator.mediaDevices.getUserMedia({
        video: {
          facingMode: "user",
          width: { ideal: 640 },
          height: { ideal: 480 },
        },
        audio: false,
      });
      this.video.srcObject = this.stream;
      this.video.muted = true;
      this.video.playsInline = true;
      await this.video.play();
      this.fpsStartedAt = performance.now();
      this.frames = 0;
      this.setState("active");
      this.loop(performance.now());
    } catch (error) {
      const name = (error as { name?: string }).name;
      this.setState(name === "NotAllowedError" || name === "SecurityError" ? "denied" : "error");
      this.stopTracks();
    }
  }

  pause(): void {
    this.stopTracks();
    this.setState("idle");
  }

  stop(): void {
    cancelAnimationFrame(this.animation);
    this.animation = 0;
    this.stopTracks();
    this.previousFrame = null;
    this.lastFaces = null;
    this.video.srcObject = null;
    this.setState("idle");
  }

  private stopTracks() {
    this.stream?.getTracks().forEach((track) => track.stop());
    this.stream = null;
  }

  private loop = (now: number): void => {
    if (this.state !== "active") return;
    this.frames += 1;
    if (now - this.lastMetricAt >= METRIC_INTERVAL_MS) {
      this.lastMetricAt = now;
      void this.measure(now);
    }
    this.animation = requestAnimationFrame(this.loop);
  };

  private async measure(now: number): Promise<void> {
    const { video } = this;
    if (!this.context || video.readyState < HTMLMediaElement.HAVE_CURRENT_DATA) return;

    this.context.drawImage(video, 0, 0, SAMPLE_WIDTH, SAMPLE_HEIGHT);
    const frame = this.context.getImageData(0, 0, SAMPLE_WIDTH, SAMPLE_HEIGHT).data;
    let sum = 0;
    let diff = 0;
    for (let index = 0; index < frame.length; index += 4) {
      const luma = frame[index] * 0.299 + frame[index + 1] * 0.587 + frame[index + 2] * 0.114;
      sum += luma;
      if (this.previousFrame) {
        diff += Math.abs(luma - this.previousFrame[index / 4]) / 255;
      }
    }
    const pixels = frame.length / 4;
    const brightness = sum / pixels / 255;
    const motion = this.previousFrame ? Math.min(1, (diff / pixels) * 6) : 0;
    const elapsed = Math.max(1, now - this.fpsStartedAt);
    const fps = Math.round((this.frames * 1000) / elapsed);
    this.frames = 0;
    this.fpsStartedAt = now;

    this.previousFrame = new Uint8ClampedArray(pixels);
    for (let index = 0, target = 0; index < frame.length; index += 4, target += 1) {
      this.previousFrame[target] =
        frame[index] * 0.299 + frame[index + 1] * 0.587 + frame[index + 2] * 0.114;
    }

    if (this.faceDetector && now - this.faceCheckAt > 700) {
      this.faceCheckAt = now;
      try {
        const faces = await this.faceDetector.detect(video);
        this.lastFaces = faces.length;
      } catch {
        this.faceDetector = null;
        this.lastFaces = null;
      }
    }

    this.onMetrics?.({
      brightness,
      motion,
      fps,
      width: video.videoWidth,
      height: video.videoHeight,
      faces: this.lastFaces,
      at: Date.now(),
    });
  }
}
