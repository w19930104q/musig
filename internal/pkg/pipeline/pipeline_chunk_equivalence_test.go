package pipeline

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/sfluor/musig/internal/pkg/fingerprint"
	"github.com/sfluor/musig/internal/pkg/model"
	"github.com/sfluor/musig/pkg/dsp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/youpy/go-wav"
)

func writePipelineChunkEquivalenceWAV(t *testing.T, path string, sampleRate int, samples []int16) {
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

func TestChunkEquivalencePipelineProcessChunks(t *testing.T) {
	const sampleRate = 44100
	const durationSeconds = 2.0
	totalFrames := int(durationSeconds * sampleRate)
	samples := make([]int16, totalFrames*2)

	for frame := int(0.1 * sampleRate); frame < int(1.9*sampleRate); frame++ {
		value := 0.3 * math.Sin(2*math.Pi*440*float64(frame)/sampleRate)
		sample := int16(math.Round(value * 32767))
		samples[2*frame] = sample
		samples[2*frame+1] = sample
	}

	dir := t.TempDir()
	originalPath := filepath.Join(dir, "original.wav")
	writePipelineChunkEquivalenceWAV(t, originalPath, sampleRate, samples)

	spectrogrammer := dsp.NewSpectrogrammer(
		model.DownsampleRatio,
		model.MaxFreq,
		model.SampleSize,
		true,
	)
	pipeline := NewPipeline(spectrogrammer, nil, fingerprint.NewDefaultFingerprinter())

	whole, err := pipeline.Process(originalPath)
	require.NoError(t, err)
	require.NotEmpty(t, whole.CMap)
	require.NotEmpty(t, whole.Fingerprint)

	cuts := []int{0, 137, 4096, 12345, 44100, 70000, totalFrames}
	chunks := make([]dsp.ChunkFile, 0, len(cuts)-1)
	for i := 0; i+1 < len(cuts); i++ {
		start, end := cuts[i], cuts[i+1]
		path := filepath.Join(dir, "chunk.wav")
		if i > 0 {
			path = filepath.Join(dir, "chunk-"+string(rune('a'+i))+".wav")
		}
		writePipelineChunkEquivalenceWAV(t, path, sampleRate, samples[2*start:2*end])
		chunks = append(chunks, dsp.ChunkFile{
			Path:      path,
			StartTime: float64(start) / float64(sampleRate),
		})
	}

	chunked, err := pipeline.ProcessChunks(chunks)
	require.NoError(t, err)

	assert.Equal(t, whole.CMap, chunked.CMap)
	assert.Equal(t, whole.Fingerprint, chunked.Fingerprint)
	assert.Equal(t, whole.Spectrogram, chunked.Spectrogram)
}
