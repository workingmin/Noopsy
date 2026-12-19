package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
)

func float(v float64) *float64 { return &v }

func validSignal() SignalInput {
	now := time.Now().Add(-time.Minute)
	return SignalInput{
		Channel:    "face",
		Feature:    "expression_valence",
		WindowFrom: now,
		WindowTo:   now.Add(15 * time.Second),
		Value:      float(0.12),
		Confidence: float(0.81),
		Quality:    float(0.93),
	}
}

func TestCapturePolicy(t *testing.T) {
	if got := capturePolicy("off", "mid"); got.FPS != 0 || got.RawUpload {
		t.Fatalf("off policy = %+v", got)
	}
	if got := capturePolicy("on_device", "mid"); got.FPS != 10 || got.UploadIntervalSec != 15 || got.RawUpload {
		t.Fatalf("mid policy = %+v", got)
	}
	if got := capturePolicy("on_device", "low"); got.FPS != 5 {
		t.Fatalf("low policy = %+v", got)
	}
}

func TestValidateSignals(t *testing.T) {
	if err := validateSignals([]SignalInput{validSignal()}); err != nil {
		t.Fatalf("valid signal rejected: %v", err)
	}

	badFeature := validSignal()
	badFeature.Feature = "raw_frame"
	if err := validateSignals([]SignalInput{badFeature}); !isValidation(err) {
		t.Fatalf("bad feature err = %v", err)
	}

	badValue := validSignal()
	badValue.Value = nil
	if err := validateSignals([]SignalInput{badValue}); !isValidation(err) {
		t.Fatalf("nil value err = %v", err)
	}

	badConfidence := validSignal()
	badConfidence.Confidence = float(1.5)
	if err := validateSignals([]SignalInput{badConfidence}); !isValidation(err) {
		t.Fatalf("bad confidence err = %v", err)
	}

	many := make([]SignalInput, maxSignalBatch+1)
	for i := range many {
		many[i] = validSignal()
	}
	if err := validateSignals(many); !isValidation(err) {
		t.Fatalf("too many err = %v", err)
	}
}

func TestBuildObservations(t *testing.T) {
	empty := buildObservations(0, map[string]int{"face": 0, "voice": 0, "behavior": 0}, nil, nil)
	if len(empty) != 1 || !strings.Contains(empty[0], "未采集") {
		t.Fatalf("empty observations = %v", empty)
	}

	quality := 0.5
	obs := buildObservations(4, map[string]int{"face": 3, "voice": 0, "behavior": 1}, map[string]float64{
		"face.gaze_off_ratio":          0.7,
		"face.engagement_score":        0.2,
		"behavior.response_latency_ms": 9000,
	}, &quality)
	joined := strings.Join(obs, " ")
	for _, want := range []string{"面部信号", "行为信号", "视线", "参与度", "作答节奏", "采集质量"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("observations missing %q: %v", want, obs)
		}
	}
}

func TestReadCallerPolicy(t *testing.T) {
	valid := ReadCaller{
		UserID: "44444444-4444-4444-8444-444444444441", TenantID: "22222222-2222-4222-8222-222222222222",
		Scope: "class", OrgIDs: []string{"33333333-3333-4333-8333-333333333332"}, AccessReason: "case-review",
	}
	if err := requireStaffRead(valid); err != nil {
		t.Fatalf("valid staff caller rejected: %v", err)
	}

	noReason := valid
	noReason.AccessReason = ""
	if err := requireStaffRead(noReason); !isValidation(err) {
		t.Fatalf("missing reason err = %v", err)
	}

	noOrgs := valid
	noOrgs.OrgIDs = nil
	if err := requireStaffRead(noOrgs); !isForbidden(err) {
		t.Fatalf("missing class orgs err = %v", err)
	}

	platform := valid
	platform.Scope = "platform"
	if err := requireStaffRead(platform); !isForbidden(err) {
		t.Fatalf("platform staff read err = %v", err)
	}
}

func TestNullableUUID(t *testing.T) {
	if got := nullableUUID("44444444-4444-4444-8444-444444444441"); got == nil {
		t.Fatal("valid uuid became nil")
	}
	for _, value := range []string{"", "dev-psy_teacher", "44444444-4444-4444-8444-44444444444z"} {
		if got := nullableUUID(value); got != nil {
			t.Fatalf("invalid uuid %q -> %v", value, got)
		}
	}
}

func TestValidateClipInput(t *testing.T) {
	valid := ClipInput{ConsentID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb2", Purpose: "risk_review", DurationSeconds: 20, ContentType: "video/mp4"}
	if err := validateClipInput(valid); err != nil {
		t.Fatalf("valid clip rejected: %v", err)
	}
	for name, mutate := range map[string]func(*ClipInput){
		"purpose":  func(in *ClipInput) { in.Purpose = "marketing" },
		"duration": func(in *ClipInput) { in.DurationSeconds = 61 },
		"type":     func(in *ClipInput) { in.ContentType = "image/png" },
		"consent":  func(in *ClipInput) { in.ConsentID = "" },
	} {
		in := valid
		mutate(&in)
		if err := validateClipInput(in); !isValidation(err) {
			t.Fatalf("%s err = %v", name, err)
		}
	}
}

func TestClipObjectKey(t *testing.T) {
	key, err := clipObjectKey("22222222-2222-4222-8222-222222222222", "11111111-1111-4111-8111-111111111111", ".mp4")
	if err != nil {
		t.Fatalf("clipObjectKey: %v", err)
	}
	if !strings.HasPrefix(key, "video/22222222-2222-4222-8222-222222222222/11111111-1111-4111-8111-111111111111/") || !strings.HasSuffix(key, ".mp4") {
		t.Fatalf("unexpected key: %s", key)
	}
	other, _ := clipObjectKey("22222222-2222-4222-8222-222222222222", "11111111-1111-4111-8111-111111111111", ".mp4")
	if key == other {
		t.Fatal("object keys must be unique")
	}
}

func TestCreateClipRequiresStorage(t *testing.T) {
	_, err := (&Service{}).CreateClip(context.Background(), "22222222-2222-4222-8222-222222222222",
		"55555555-5555-4555-8555-555555555551", "11111111-1111-4111-8111-111111111111",
		ClipInput{ConsentID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb2", Purpose: "risk_review", DurationSeconds: 20, ContentType: "video/mp4"},
		nil, 0)
	var domain *apperr.Error
	if !errors.As(err, &domain) || domain.Code != "STORAGE_UNAVAILABLE" {
		t.Fatalf("missing storage err = %v", err)
	}
}

func isValidation(err error) bool {
	var domain *apperr.Error
	return errors.As(err, &domain) && domain.Code == "VALIDATION_FAILED"
}

func isForbidden(err error) bool {
	var domain *apperr.Error
	return errors.As(err, &domain) && domain.Status == 403
}
