package dsp

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/sfluor/musig/internal/pkg/fingerprint"
	"github.com/sfluor/musig/internal/pkg/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/youpy/go-wav"
)

func writeChunkEquivalenceWAV(t *testing.T, path string, sampleRate int, samples []int16) {
	t.Helper()

	file, err := os.Create(path)
	require.NoError(t, err)
	defer file.Close()

	frames := len(samples) / 2
	writer := wav.NewWriter(file, uint32(frames), 2, uint32(sampleRate), 16)
	wavSamples := make([]wav.Sample, frames)
	for i := range wavSamples {
		wavSamples[i].Values[0] = int(samples[2*i])
		wavSamples[i].Values[1] = int(samples[2*i+1])
	}
	require.NoError(t, writer.WriteSamples(wavSamples))
}

func chunkEquivalenceAudio() ([]int16, int, int) {
	const sampleRate = 44100
	const durationSeconds = 3.0
	totalFrames := int(durationSeconds * sampleRate)
	samples := make([]int16, totalFrames*2)

	addTone := func(startSeconds, endSeconds, frequency float64) {
		start := int(startSeconds * sampleRate)
		end := int(endSeconds * sampleRate)
		fade := int(0.01 * sampleRate)

		for frame := start; frame < end; frame++ {
			envelope := 1.0
			switch {
			case frame-start < fade:
				envelope = float64(frame-start) / float64(fade)
			case end-frame < fade:
				envelope = float64(end-frame) / float64(fade)
			}

			value := 0.35 * envelope * math.Sin(2*math.Pi*frequency*float64(frame-start)/sampleRate)
			sample := int16(math.Round(value * 32767))
			samples[2*frame] = sample
			samples[2*frame+1] = sample
		}
	}

	// Leading and trailing silence plus a silent gap between two notes.
	addTone(0.20, 1.40, 440)
	addTone(1.60, 2.80, 880)

	return samples, sampleRate, totalFrames
}

func analyzeChunkEquivalenceWAV(t *testing.T, s *Spectrogrammer, path string) ([][]float64, float64, []model.ConstellationPoint, map[model.EncodedKey]model.TableValue) {
	t.Helper()

	file, err := os.Open(path)
	require.NoError(t, err)
	defer file.Close()

	spec, sampleRate, err := s.Spectrogram(file)
	require.NoError(t, err)

	cMap := s.ConstellationMap(spec, sampleRate)
	fingerprints := fingerprint.NewDefaultFingerprinter().Fingerprint(0, cMap)
	return spec, sampleRate, cMap, fingerprints
}

func TestChunkEquivalenceMatchesWholeFile(t *testing.T) {
	samples, sampleRate, totalFrames := chunkEquivalenceAudio()
	dir := t.TempDir()
	originalPath := filepath.Join(dir, "original.wav")
	writeChunkEquivalenceWAV(t, originalPath, sampleRate, samples)

	s := NewSpectrogrammer(model.DownsampleRatio, model.MaxFreq, model.SampleSize, true)
	wantSpec, gotSampleRate, wantCMap, wantFingerprint := analyzeChunkEquivalenceWAV(t, s, originalPath)
	require.Equal(t, float64(sampleRate), gotSampleRate)
	require.NotEmpty(t, wantSpec)
	require.NotEmpty(t, wantCMap)
	require.NotEmpty(t, wantFingerprint)

	partitions := [][]int{
		{0, 4096, 8192, totalFrames},
		{0, 1, 4095, 4096, 4097, 8820, 20000, 44100, 65537, 88200, totalFrames - 1, totalFrames},
		{0, 12345, 54321, 98765, totalFrames},
		{0, 100, 200, 300, 1000, 5000, 10000, 30000, 70000, 120000, totalFrames},
		// Cuts exactly at the edges of the leading, middle and trailing silence.
		{0, 8820, 61740, 70560, 123480, totalFrames},
	}

	for partitionIndex, cuts := range partitions {
		t.Run(string(rune('A'+partitionIndex)), func(t *testing.T) {
			chunks := make([]ChunkFile, 0, len(cuts)-1)
			for i := 0; i+1 < len(cuts); i++ {
				start, end := cuts[i], cuts[i+1]
				if start >= end {
					t.Fatalf("invalid chunk cuts: %d >= %d", start, end)
				}

				chunkPath := filepath.Join(dir, "chunk-"+string(rune('A'+partitionIndex))+"-"+string(rune('a'+i))+".wav")
				chunkSamples := samples[2*start : 2*end]
				writeChunkEquivalenceWAV(t, chunkPath, sampleRate, chunkSamples)

				chunks = append(chunks, ChunkFile{
					Path:      chunkPath,
					StartTime: float64(start) / float64(sampleRate),
				})
			}

			spec, sampleRate, startTime, err := s.SpectrogramChunkFiles(chunks)
			require.NoError(t, err)
			require.Equal(t, 0.0, startTime)
			require.Equal(t, float64(sampleRate), sampleRate)

			cMap := s.ConstellationMapWithOffset(spec, sampleRate, startTime)
			fingerprints := fingerprint.NewDefaultFingerprinter().Fingerprint(0, cMap)

			assert.Equal(t, wantSpec, spec, "partition %d changed the spectrogram", partitionIndex)
			assert.Equal(t, wantCMap, cMap, "partition %d changed peak times or frequencies", partitionIndex)
			assert.Equal(t, wantFingerprint, fingerprints, "partition %d changed fingerprints", partitionIndex)
		})
	}
}

func TestChunkEquivalenceConstellationOffset(t *testing.T) {
	s := NewSpectrogrammer(model.DownsampleRatio, model.MaxFreq, model.SampleSize, false)
	const sampleRate = 44100.0

	row := make([]float64, 512)
	row[41] = 100
	spec := [][]float64{make([]float64, 512), make([]float64, 512), row, make([]float64, 512)}

	const offset = 1.5
	cMap := s.ConstellationMapWithOffset(spec, sampleRate, offset)
	require.Len(t, cMap, 1)

	timeStep := model.DownsampleRatio * model.SampleSize / sampleRate
	assert.InDelta(t, offset+2*timeStep, cMap[0].Time, 1e-12)
	assert.InDelta(t, 41*sampleRate/model.DownsampleRatio/model.SampleSize, cMap[0].Freq, 1e-9)
}
