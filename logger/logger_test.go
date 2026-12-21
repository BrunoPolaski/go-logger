package logger

import (
	"bytes"
	"log"
	"strings"
	"sync"
	"testing"
)

func newTestLogger(level string) *bytes.Buffer {
	var buf bytes.Buffer
	LogLevel = level
	Logger = log.New(&buf, "", log.Lshortfile)

	return &buf
}

func TestCallerLocation(t *testing.T) {
	buf := newTestLogger("info")

	Info("x")

	out := buf.String()
	if !strings.Contains(out, "logger_test.go:") {
		t.Fatalf("wrong caller: %q", out)
	}

	if !strings.Contains(out, "[INFO]") {
		t.Fatalf("missing prefix: %q", out)
	}
}

func TestConcurrentLevels(t *testing.T) {
	buf := newTestLogger("info")

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(2)
		go func() { defer wg.Done(); Info("info") }()
		go func() { defer wg.Done(); Error("error") }()
	}
	wg.Wait()

	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		switch {
		case strings.HasSuffix(line, "info") && !strings.Contains(line, "[INFO]"):
			t.Fatalf("bad info line: %q", line)
		case strings.HasSuffix(line, "error") && !strings.Contains(line, "[ERROR]"):
			t.Fatalf("bad error line: %q", line)
		}
	}
}

func TestWarnLevelFiltersInfo(t *testing.T) {
	buf := newTestLogger("warn")

	Info("hidden")
	Warn("shown")

	out := buf.String()
	if strings.Contains(out, "hidden") || !strings.Contains(out, "shown") {
		t.Fatalf("unexpected output: %q", out)
	}
}
