package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLoggerOmitsRawStorageErrors(t *testing.T) {
	var buf bytes.Buffer
	newLogger(&buf).Warn("文件清理待重试", "id", 1, "error", errors.New("private-marker"))
	var entry map[string]any
	if json.Unmarshal(buf.Bytes(), &entry) != nil || entry["id"] != float64(1) || strings.Contains(buf.String(), "private-marker") {
		t.Fatal(buf.String())
	}
}
