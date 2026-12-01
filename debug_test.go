package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

type capturedConsole struct{ bytes.Buffer }

func (*capturedConsole) Close() error { return nil }

func TestDebugLoggingToggle(t *testing.T) {
	var logger consoleLogger
	logger.printf("hidden")
	if logger.enabled() {
		t.Fatal("debug logging must start disabled")
	}
	out := &capturedConsole{}
	logger.out = out
	logger.printf("download %d", 42)
	if !strings.Contains(out.String(), "[DEBUG] download 42") {
		t.Fatalf("missing debug message: %q", out.String())
	}
	logger.out = nil
	before := out.String()
	logger.printf("hidden again")
	if out.String() != before {
		t.Fatal("disabled logging wrote output")
	}
}

func TestDebugConsoleConfigCompatibility(t *testing.T) {
	if DefaultConfig().DebugConsole {
		t.Fatal("default must be disabled")
	}
	var cfg Config
	if err := json.Unmarshal([]byte(`{"language":"en"}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.DebugConsole {
		t.Fatal("existing configurations must default to disabled")
	}
	cfg.DebugConsole = true
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var restored Config
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if !restored.DebugConsole {
		t.Fatal("debug preference was not preserved")
	}
}
