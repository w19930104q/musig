package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodingDecodingValue(t *testing.T) {
	for _, tv := range []TableValue{
		{123, 123},
		{1, 5},
		{9, 1000000},
		{3255, 42},
	} {
		encoded := tv.Bytes()
		arr, err := ValuesFromBytes(encoded)
		decoded := arr[0]
		require.NoError(t, err)
		encoded2 := decoded.Bytes()

		assert.Equal(t, tv, decoded)
		assert.Equal(t, encoded, encoded2)
	}
}

func TestDecodingMultipleValues(t *testing.T) {
	arr := []TableValue{
		{123, 123},
		{1, 5},
		{9, 1000000},
		{3255, 42},
	}

	var b []byte

	for _, v := range arr {
		b = append(b, v.Bytes()...)
	}

	res, err := ValuesFromBytes(b)
	require.NoError(t, err)
	assert.Equal(t, arr, res)
}

func TestAnchorKeyEncodingKeepsDeltaTimeDistinct(t *testing.T) {
	anchor := ConstellationPoint{Freq: 10 * freqStep}
	shortPoint := ConstellationPoint{Freq: 20 * freqStep, Time: deltaTimeStep}
	longPoint := ConstellationPoint{Freq: 20 * freqStep, Time: 513 * deltaTimeStep}

	shortKey := NewAnchorKey(anchor, shortPoint).Encode()
	longKey := NewAnchorKey(anchor, longPoint).Encode()

	assert.NotEqual(t, shortKey, longKey)

	// Frequencies occupy the lower 18 bits, so the quantized delta time is
	// stored in the upper 14 bits without overlapping the frequency fields.
	assert.Equal(t, EncodedKey(20|(10<<9)|(1<<18)), shortKey)
	assert.Equal(t, EncodedKey(20|(10<<9)|(513<<18)), longKey)
}

func TestAnchorKeyEncodingPreservesShortDeltaTimeValues(t *testing.T) {
	anchor := ConstellationPoint{Freq: 42 * freqStep}
	point := ConstellationPoint{Freq: 123 * freqStep, Time: 3 * deltaTimeStep}

	key := NewAnchorKey(anchor, point).Encode()

	assert.Equal(t, EncodedKey(123|(42<<9)|(3<<18)), key)
}
