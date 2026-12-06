package dsp

import (
	"math"

	"github.com/sfluor/musig/internal/pkg/model"
	"github.com/sfluor/musig/pkg/stats"
)

// MatchScore computes a match score between the two transformed audio samples (into a list of Key + TableValue)
func MatchScore(sample, match map[model.EncodedKey]model.TableValue) float64 {
	// Will hold a list of points (time in the sample sound file, time in the matched database sound file)
	points := [2][]float64{}
	matches := 0.0
	offsetCounts := make(map[int64]int)
	for k, sampleValue := range sample {
		if matchValue, ok := match[k]; ok {
			points[0] = append(points[0], float64(sampleValue.AnchorTimeMs))
			points[1] = append(points[1], float64(matchValue.AnchorTimeMs))
			offset := int64(matchValue.AnchorTimeMs) - int64(sampleValue.AnchorTimeMs)
			offsetCounts[offset]++
			matches++
		}
	}

	if matches == 0 {
		return 0
	}

	corr := stats.Correlation(points[0], points[1])
	score := corr * corr * matches
	if !math.IsNaN(score) {
		return score
	}

	// A sustained note or a small set of stable peaks can produce several
	// hashes whose retained anchor times are all identical. Pearson
	// correlation is then undefined because one time series has no variance.
	// In that case, count the evidence sharing the same sample-to-song offset.
	return float64(bestOffsetCount(offsetCounts))
}

func bestOffsetCount(offsetCounts map[int64]int) int {
	best := 0
	for _, count := range offsetCounts {
		if count > best {
			best = count
		}
	}
	return best
}
