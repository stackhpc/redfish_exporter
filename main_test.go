package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/common/promslog"
	"github.com/stretchr/testify/require"
)

func TestDefaultLogDestination(t *testing.T) {
	cfg, file := parseFlags(kingpin.New("exporter", ""), nil)
	require.Nil(t, file)
	require.Nil(t, cfg.Writer)
}

func TestLogFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exporter log")
	for _, msg := range []string{"first", "second"} {
		cfg, file := parseFlags(kingpin.New("exporter", ""), []string{
			"--log.file=" + path, "--log.format=json", "--log.level=warn",
		})
		require.NotNil(t, file)
		logger := promslog.New(&cfg)
		logger.Info("filtered")
		logger.Warn(msg)
		require.NoError(t, file.Close())
	}

	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()
	decoder := json.NewDecoder(f)
	for _, msg := range []string{"first", "second"} {
		var entry struct{ Msg string }
		require.NoError(t, decoder.Decode(&entry))
		require.Equal(t, msg, entry.Msg)
	}
	require.ErrorIs(t, decoder.Decode(new(any)), io.EOF)
}
