package dsp

import (
	"io"
	"os"

	"github.com/pkg/errors"
	"github.com/sfluor/musig/internal/pkg/sound"
)

// ChunkFile is one WAV slice of a recording. For a consecutive sequence, the
// StartTime of the first chunk is used as the origin of the global timeline;
// every later chunk must be the adjacent slice after the previous one.
//
// Chunks passed to SpectrogramChunkFiles must be consecutive slices of the
// same recording. Their boundaries are stream boundaries only; the FFT frame
// grid is not restarted at those boundaries.
type ChunkFile struct {
	Path      string
	StartTime float64
}

// ChunkReader concatenates several audio readers into one continuous PCM
// stream. It carries an analysis read across chunk boundaries instead of
// making each chunk start a new spectrogram frame grid.
type ChunkReader struct {
	readers []sound.Reader
	index   int
}

type frameReader interface {
	ReadFrames(dst []float64) (int, error)
}

// NewChunkReader creates a continuous reader from consecutive chunks.
// All chunks must use the same sample rate.
func NewChunkReader(readers ...sound.Reader) (*ChunkReader, error) {
	if len(readers) == 0 {
		return nil, errors.New("at least one audio chunk is required")
	}

	sampleRate := readers[0].SampleRate()
	for _, reader := range readers[1:] {
		if reader.SampleRate() != sampleRate {
			return nil, errors.Errorf(
				"audio chunks have different sample rates: %v and %v",
				sampleRate,
				reader.SampleRate(),
			)
		}
	}

	return &ChunkReader{readers: readers}, nil
}

// SampleRate returns the shared sample rate of the chunks.
func (r *ChunkReader) SampleRate() float64 {
	return r.readers[0].SampleRate()
}

// Read fills dst from the current chunk and continues with the next chunk
// when a fixed analysis block crosses a chunk boundary.
func (r *ChunkReader) Read(dst []float64) (int, error) {
	if len(dst) == 0 {
		return 0, nil
	}

	total := 0
	for total < len(dst) && r.index < len(r.readers) {
		var n int
		var err error
		if framed, ok := r.readers[r.index].(frameReader); ok {
			n, err = framed.ReadFrames(dst[total:])
		} else {
			n, err = r.readers[r.index].Read(dst[total:])
		}
		total += n

		if err != nil {
			if err == io.EOF {
				r.index++
				continue
			}
			return total, err
		}

		if n == 0 {
			// A Reader is allowed to return zero bytes with a nil error.
			// Returning now lets the spectrogram loop handle the short read.
			return total, nil
		}
	}

	if total == len(dst) {
		return total, nil
	}
	if r.index >= len(r.readers) {
		return total, io.EOF
	}
	return total, nil
}

// SpectrogramChunks analyses consecutive audio readers as one continuous
// recording. The returned matrix uses the same frame numbering as a single
// reader containing the concatenated chunks.
func (s *Spectrogrammer) SpectrogramChunks(chunks []sound.Reader) ([][]float64, float64, error) {
	reader, err := NewChunkReader(chunks...)
	if err != nil {
		return nil, 0, err
	}
	return s.SpectrogramReader(reader)
}

// SpectrogramChunkFiles opens consecutive WAV chunk files and analyses them
// as one continuous recording. It returns the start time of the first chunk
// so callers can place the resulting points on the original timeline.
func (s *Spectrogrammer) SpectrogramChunkFiles(chunkFiles []ChunkFile) ([][]float64, float64, float64, error) {
	if len(chunkFiles) == 0 {
		return nil, 0, 0, errors.New("at least one chunk file is required")
	}

	files := make([]*os.File, 0, len(chunkFiles))
	readers := make([]sound.Reader, 0, len(chunkFiles))
	closeFiles := func() {
		for _, file := range files {
			_ = file.Close()
		}
	}

	for _, chunk := range chunkFiles {
		file, err := os.Open(chunk.Path)
		if err != nil {
			closeFiles()
			return nil, 0, 0, errors.Wrapf(err, "error opening audio chunk %q", chunk.Path)
		}
		files = append(files, file)

		reader, err := sound.NewWAVReader(file)
		if err != nil {
			closeFiles()
			return nil, 0, 0, errors.Wrapf(err, "error reading WAV chunk %q", chunk.Path)
		}
		readers = append(readers, reader)
	}

	spec, sampleRate, err := s.SpectrogramChunks(readers)
	closeFiles()
	if err != nil {
		return nil, 0, 0, err
	}

	return spec, sampleRate, chunkFiles[0].StartTime, nil
}
