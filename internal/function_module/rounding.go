package functionmodule

import (
	"math"
	"sort"
)

func applyRounding(value float64, mode RoundingMode) float64 {
	switch mode {
	case RoundingRound:
		return math.Round(value)
	case RoundingCeil:
		return math.Ceil(value)
	case RoundingFloor:
		return math.Floor(value)
	default:
		return value
	}
}

func balancedRound(values []float64, targetTotal float64) []float64 {
	result := make([]float64, len(values))
	if len(values) == 0 {
		return result
	}

	target := int(math.Round(targetTotal))
	if target < 0 {
		target = 0
	}

	type remainder struct {
		index int
		value float64
	}

	remainders := make([]remainder, 0, len(values))
	sum := 0
	for i, value := range values {
		if value < 0 {
			value = 0
		}

		base := math.Floor(value)
		result[i] = base
		sum += int(base)
		remainders = append(remainders, remainder{
			index: i,
			value: value - base,
		})
	}

	sort.SliceStable(remainders, func(i, j int) bool {
		return remainders[i].value > remainders[j].value
	})

	left := target - sum
	for left > 0 {
		for _, item := range remainders {
			if left == 0 {
				break
			}
			result[item.index]++
			left--
		}
	}

	for left < 0 {
		changed := false
		for i := len(remainders) - 1; i >= 0; i-- {
			index := remainders[i].index
			if result[index] <= 0 {
				continue
			}
			result[index]--
			left++
			changed = true
			if left == 0 {
				break
			}
		}
		if !changed {
			break
		}
	}

	return result
}
