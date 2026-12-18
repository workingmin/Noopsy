package assessment

import (
	"encoding/json"
	"strings"
	"testing"
)

func raw(value string) json.RawMessage { return json.RawMessage(value) }

func testItems() []Item {
	return []Item{
		{ID: "i1", Seq: 1, Dimension: "mood", Options: []Option{{Value: 0}, {Value: 1}, {Value: 2}, {Value: 3}}},
		{ID: "i2", Seq: 2, Dimension: "mood", Options: []Option{{Value: 0}, {Value: 1}, {Value: 2}, {Value: 3}}},
		{ID: "i3", Seq: 3, Dimension: "sleep", Options: []Option{{Value: 0}, {Value: 1}, {Value: 2}, {Value: 3}}},
	}
}

func TestScoreTotalDimensionAndBand(t *testing.T) {
	rule := ScoringRule{Bands: []Band{
		{Min: 0, Max: 2, Level: "green"},
		{Min: 3, Max: 4, Level: "yellow"},
		{Min: 5, Max: 9, Level: "red"},
	}}
	outcome, err := Score(testItems(), rule, map[string]json.RawMessage{
		"i1": raw("1"), "i2": raw("1"), "i3": raw("1"),
	}, 600)
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	if outcome.Total != 3 || outcome.RiskLevel != "yellow" {
		t.Fatalf("total=%v level=%s", outcome.Total, outcome.RiskLevel)
	}
	if outcome.Dimensions["mood"] != 2 || outcome.Dimensions["sleep"] != 1 {
		t.Fatalf("dimensions=%v", outcome.Dimensions)
	}
}

func TestScoreReverseWeightAndArray(t *testing.T) {
	items := []Item{
		{ID: "r", Dimension: "mood", ReverseScored: true, Weight: 2,
			Options: []Option{{Value: 0}, {Value: 1}, {Value: 2}, {Value: 3}}},
		{ID: "m", Dimension: "mood", Options: []Option{{Value: 1}, {Value: 2}, {Value: 3}}},
	}
	rule := ScoringRule{Bands: []Band{{Min: 0, Max: 100, Level: "green"}}}
	outcome, err := Score(items, rule, map[string]json.RawMessage{
		"r": raw("1"), "m": raw("[1,2]"),
	}, 600)
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	if outcome.Total != 7 {
		t.Fatalf("total=%v want 7", outcome.Total)
	}
}

func TestScoreValidityFlags(t *testing.T) {
	items := make([]Item, 0, 6)
	answers := map[string]json.RawMessage{}
	for i := 0; i < 6; i++ {
		id := "q" + string(rune('a'+i))
		items = append(items, Item{ID: id, Dimension: "mood", Options: []Option{{Value: 0}, {Value: 1}, {Value: 2}, {Value: 3}}})
		answers[id] = raw("2")
	}
	rule := ScoringRule{
		Bands:    []Band{{Min: 0, Max: 24, Level: "green"}},
		Validity: ValidityRule{MinDurationSeconds: 120, MaxIdenticalRatio: 0.8},
	}
	outcome, err := Score(items, rule, answers, 30)
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	if outcome.Validity["too_fast"] != true {
		t.Fatalf("too_fast missing: %v", outcome.Validity)
	}
	if outcome.Validity["straight_lining"] != true {
		t.Fatalf("straight_lining missing: %v", outcome.Validity)
	}
}

func TestScoreRejectsMissingAndUnknownOption(t *testing.T) {
	rule := ScoringRule{Bands: []Band{{Min: 0, Max: 9, Level: "green"}}}
	if _, err := Score(testItems(), rule, map[string]json.RawMessage{"i1": raw("1"), "i2": raw("1")}, 600); err == nil {
		t.Fatal("missing answer accepted")
	}
	if _, err := Score(testItems(), rule, map[string]json.RawMessage{
		"i1": raw("9"), "i2": raw("1"), "i3": raw("1"),
	}, 600); err == nil || !strings.Contains(err.Error(), "not in options") {
		t.Fatalf("unknown option error = %v", err)
	}
}
