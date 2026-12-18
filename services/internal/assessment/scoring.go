package assessment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// ScoreOutcome is the computed result of one submission.
type ScoreOutcome struct {
	Total      float64
	Dimensions map[string]float64
	RiskLevel  string
	Band       *Band
	Validity   map[string]any
}

// Score computes item, dimension and total scores plus validity flags.
func Score(items []Item, rule ScoringRule, answers map[string]json.RawMessage, durationSeconds int) (ScoreOutcome, error) {
	outcome := ScoreOutcome{
		Dimensions: map[string]float64{},
		RiskLevel:  "green",
		Validity:   map[string]any{"answered": len(answers), "total": len(items)},
	}
	if len(items) == 0 {
		return outcome, fmt.Errorf("instrument has no items")
	}

	rawCounts := map[string]int{}
	for _, item := range items {
		raw, ok := answers[item.ID]
		if !ok {
			return outcome, fmt.Errorf("item %s unanswered", item.ID)
		}
		score, err := itemScore(item, raw)
		if err != nil {
			return outcome, err
		}
		outcome.Total += score
		outcome.Dimensions[item.Dimension] += score
		rawCounts[string(bytes.TrimSpace(raw))]++
	}

	outcome.RiskLevel, outcome.Band = riskFor(outcome.Total, rule.Bands)

	if min := rule.Validity.MinDurationSeconds; min > 0 && float64(durationSeconds) < min {
		outcome.Validity["too_fast"] = true
	}
	if threshold := rule.Validity.MaxIdenticalRatio; threshold > 0 && len(items) >= 5 {
		maxSame := 0
		for _, count := range rawCounts {
			if count > maxSame {
				maxSame = count
			}
		}
		if ratio := float64(maxSame) / float64(len(items)); ratio > threshold {
			outcome.Validity["straight_lining"] = true
			outcome.Validity["identical_ratio"] = ratio
		}
	}
	return outcome, nil
}

func itemScore(item Item, raw json.RawMessage) (float64, error) {
	values, err := parseAnswer(raw)
	if err != nil {
		return 0, fmt.Errorf("item %s: %w", item.ID, err)
	}
	if len(values) == 0 {
		return 0, fmt.Errorf("item %s: empty answer", item.ID)
	}
	allowed := map[float64]struct{}{}
	maxOption := 0.0
	for _, option := range item.Options {
		allowed[option.Value] = struct{}{}
		if option.Value > maxOption {
			maxOption = option.Value
		}
	}
	total := 0.0
	for _, value := range values {
		if len(allowed) > 0 {
			if _, ok := allowed[value]; !ok {
				return 0, fmt.Errorf("item %s: value %v not in options", item.ID, value)
			}
		}
		total += value
	}
	if item.ReverseScored {
		total = maxOption*float64(len(values)) - total
	}
	weight := item.Weight
	if weight == 0 {
		weight = 1
	}
	return total * weight, nil
}

func parseAnswer(raw json.RawMessage) ([]float64, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, fmt.Errorf("null answer")
	}
	if trimmed[0] == '[' {
		var values []float64
		if err := json.Unmarshal(trimmed, &values); err != nil {
			return nil, fmt.Errorf("invalid array answer")
		}
		return values, nil
	}
	var value float64
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return nil, fmt.Errorf("answer must be a number or number array")
	}
	return []float64{value}, nil
}

func riskFor(total float64, bands []Band) (string, *Band) {
	if len(bands) == 0 {
		return "green", nil
	}
	sorted := make([]Band, len(bands))
	copy(sorted, bands)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Min < sorted[j].Min })
	for i := range sorted {
		band := &sorted[i]
		if total >= band.Min && (band.Max == 0 || total <= band.Max) {
			return band.Level, band
		}
	}
	if total < sorted[0].Min {
		return "green", nil
	}
	last := &sorted[len(sorted)-1]
	return last.Level, last
}
