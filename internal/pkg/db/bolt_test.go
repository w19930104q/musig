package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sfluor/musig/internal/pkg/model"
	"github.com/stretchr/testify/require"
)

func TestBoltDB(t *testing.T) {
	testFile := "/tmp/test.db"
	db, err := NewBoltDB(testFile)
	require.NoError(t, err)

	testDatabase(t, db)

	err = os.Remove(testFile)
	require.NoError(t, err)
}

func TestBoltDBLongAnchorKeyRoundTrip(t *testing.T) {
	db, err := NewBoltDB(filepath.Join(t.TempDir(), "long-anchor.db"))
	require.NoError(t, err)
	defer db.Close()

	shortKey := (&model.AnchorKey{AnchorFreq: 100, PointFreq: 200, DeltaT: 0.001}).Encode()
	longKey := (&model.AnchorKey{AnchorFreq: 100, PointFreq: 200, DeltaT: 0.401}).Encode()
	require.NotEqual(t, shortKey, longKey)

	values := map[model.EncodedKey]model.TableValue{
		shortKey: {AnchorTimeMs: 100, SongID: 1},
		longKey:  {AnchorTimeMs: 200, SongID: 2},
	}
	require.NoError(t, db.Set(values))

	got, err := db.Get([]model.EncodedKey{shortKey, longKey})
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, []model.TableValue{values[shortKey]}, got[shortKey])
	require.Equal(t, []model.TableValue{values[longKey]}, got[longKey])
}
