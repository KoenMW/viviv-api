package model

import (
	"errors"
	"math"
	"slices"
	"sort"

	"go-api/src/domain/core"
)

type Score struct {
	Topic string  `json:"topic"`
	Value float64 `json:"value"`
}

type Result struct {
	NumOfResults int     `json:"numOfResults"`
	Alpha        float64 `json:"alpha"`
	Coordinates  Point   `json:"-"`
	Postcode     string  `json:"postcode"`
	Scores       []Score `json:"scores"`
}

func (r *Result) Validate() error {
	if r.NumOfResults <= 0 {
		return errors.New(core.InvalidResultAmount)
	}
	if r.Alpha < 1.0 {
		return errors.New(core.InvalidAlpha)
	}
	if r.Postcode == "" {
		return errors.New(core.EmptyPostcode)
	}
	if len(r.Scores) == 0 {
		return errors.New(core.MissingScores)
	}
	var categories []string
	for _, score := range r.Scores {
		if score.Topic == "" {
			return errors.New(core.MissingTopic)
		}

		duplicate := slices.Contains(categories, score.Topic)
		if duplicate {
			return errors.New(core.DuplicateCategories)
		}

		categories = append(categories, score.Topic)
		if score.Value < 0 {
			return errors.New(core.InvalidScore)
		}
	}

	return nil
}

func (r *Result) CalculateQueryAmount() map[string]int {
	scoreLen := len(r.Scores)
	if scoreLen == 0 || r.NumOfResults <= 0 {
		return map[string]int{}
	}

	min, max := MinMax(r.Scores)
	badness := ScoresToBadness(r.Scores, min, max)
	EmphasiseBadness(badness, r.Alpha)
	Normalize(badness)
	amounts := Allocate(badness, r.NumOfResults)
	if scoreLen > 1 {
		EnforceMinimumCategories(amounts, badness)
	}

	return amounts
}

func MinMax(scores []Score) (float64, float64) {
	min := scores[0].Value
	max := scores[0].Value

	for _, s := range scores[1:] {
		if s.Value < min {
			min = s.Value
		}
		if s.Value > max {
			max = s.Value
		}
	}
	return min, max
}

func ScoresToBadness(scores []Score, min, max float64) []Score {
	badness := make([]Score, len(scores))

	if max == min {
		for i, s := range scores {
			badness[i] = Score{s.Topic, 1.0}
		}
		return badness
	}

	for i, s := range scores {
		badness[i] = Score{
			Topic: s.Topic,
			Value: (max - s.Value) / (max - min),
		}
	}
	return badness
}

func EmphasiseBadness(badness []Score, alpha float64) {
	for i := range badness {
		badness[i].Value = math.Pow(badness[i].Value, alpha)
	}
}

func Normalize(weights []Score) {
	sum := 0.0
	for _, s := range weights {
		sum += s.Value
	}

	if sum == 0 {
		equal := 1.0 / float64(len(weights))
		for i := range weights {
			weights[i].Value = equal
		}
		return
	}

	for i := range weights {
		weights[i].Value /= sum
	}
}

func Allocate(normalized []Score, total int) map[string]int {
	type remainder struct {
		topic    string
		fraction float64
	}

	amounts := make(map[string]int, len(normalized))

	allZero := checkForZero(normalized)
	if allZero {
		for _, s := range normalized {
			amounts[s.Topic] = 0
		}

		return amounts
	}

	remainders := make([]remainder, 0, len(normalized))

	used := 0
	for _, s := range normalized {
		raw := s.Value * float64(total)
		floor := int(math.Floor(raw))
		amounts[s.Topic] = floor
		used += floor

		remainders = append(remainders, remainder{
			topic:    s.Topic,
			fraction: raw - float64(floor),
		})
	}

	remaining := total - used

	sort.Slice(remainders, func(i, j int) bool {
		return remainders[i].fraction > remainders[j].fraction
	})

	for i := range remaining {
		amounts[remainders[i].topic]++
	}

	return amounts
}

func checkForZero(normalized []Score) bool {
	allZero := true
	for _, s := range normalized {
		if s.Value > 0 {
			allZero = false
			break
		}
	}

	return allZero
}

func EnforceMinimumCategories(
	amounts map[string]int,
	weights []Score,
) {
	nonZero := 0
	for _, n := range amounts {
		if n > 0 {
			nonZero++
		}
	}

	if nonZero >= 2 {
		return
	}

	sort.Slice(weights, func(i, j int) bool {
		return weights[i].Value > weights[j].Value
	})

	second := weights[1].Topic
	if amounts[second] == 0 {
		amounts[second] = 1

		var best string
		max := -1
		for cat, n := range amounts {
			if n > max && cat != second {
				best = cat
				max = n
			}
		}
		amounts[best]--
	}
}
