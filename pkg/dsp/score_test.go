package dsp

import (
	"math"
	"testing"

	"github.com/sfluor/musig/internal/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tableValue(songID uint32, anchorTimeMs uint32) model.TableValue {
	return model.TableValue{SongID: songID, AnchorTimeMs: anchorTimeMs}
}

func TestMatchScoreWithoutEvidenceReturnsZero(t *testing.T) {
	assert.Equal(t, 0.0, MatchScore(nil, nil))

	sample := map[model.EncodedKey]model.TableValue{
		1: tableValue(0, 100),
	}
	match := map[model.EncodedKey]model.TableValue{
		2: tableValue(1, 200),
	}
	assert.Equal(t, 0.0, MatchScore(sample, match))
}

func TestMatchScoreStableOffsetReturnsFiniteScore(t *testing.T) {
	t.Run("single matching anchor", func(t *testing.T) {
		sample := map[model.EncodedKey]model.TableValue{
			1: tableValue(0, 185),
		}
		match := map[model.EncodedKey]model.TableValue{
			1: tableValue(1, 9195),
		}

		score := MatchScore(sample, match)
		require.False(t, math.IsNaN(score))
		assert.Equal(t, 1.0, score)
	})

	t.Run("several matches share one constant offset", func(t *testing.T) {
		sample := make(map[model.EncodedKey]model.TableValue, 5)
		match := make(map[model.EncodedKey]model.TableValue, 5)
		for i := model.EncodedKey(1); i <= 5; i++ {
			sample[i] = tableValue(0, 185)
			match[i] = tableValue(1, 9195)
		}

		score := MatchScore(sample, match)
		require.False(t, math.IsNaN(score))
		assert.Equal(t, 5.0, score)
	})
}

func TestMatchScorePreservesCorrelatedTimeScore(t *testing.T) {
	sample := map[model.EncodedKey]model.TableValue{
		1: tableValue(0, 0),
		2: tableValue(0, 100),
		3: tableValue(0, 200),
		4: tableValue(0, 300),
	}
	match := map[model.EncodedKey]model.TableValue{
		1: tableValue(1, 1000),
		2: tableValue(1, 1100),
		3: tableValue(1, 1200),
		4: tableValue(1, 1300),
	}

	assert.InDelta(t, 4.0, MatchScore(sample, match), 1e-12)
}

func TestMatchScoreHighCorrelationStillRanksAboveSingleStableMatch(t *testing.T) {
	strong := map[model.EncodedKey]model.TableValue{
		1: tableValue(0, 0),
		2: tableValue(0, 100),
		3: tableValue(0, 200),
		4: tableValue(0, 300),
		5: tableValue(0, 400),
	}
	strongMatch := map[model.EncodedKey]model.TableValue{
		1: tableValue(1, 1000),
		2: tableValue(1, 1100),
		3: tableValue(1, 1200),
		4: tableValue(1, 1300),
		5: tableValue(1, 1400),
	}
	stableSingle := map[model.EncodedKey]model.TableValue{
		1: tableValue(0, 185),
	}
	stableSingleMatch := map[model.EncodedKey]model.TableValue{
		1: tableValue(1, 9195),
	}

	assert.True(t, MatchScore(strong, strongMatch) > MatchScore(stableSingle, stableSingleMatch))
}
