package otellog

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLoggerInfoFormat(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf)
	l.Info("inference completed", map[string]any{"inference_id": "abc"})

	var rec record
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("log não é JSON válido: %v", err)
	}
	if rec.SeverityText != "INFO" {
		t.Errorf("SeverityText esperado INFO, veio %q", rec.SeverityText)
	}
	if rec.Body != "inference completed" {
		t.Errorf("Body incorreto: %q", rec.Body)
	}
	if rec.Attributes["inference_id"] != "abc" {
		t.Errorf("Attributes incorreto: %v", rec.Attributes)
	}
	if rec.Timestamp == "" {
		t.Error("Timestamp ausente")
	}
}

func TestLoggerError(t *testing.T) {
	var buf bytes.Buffer
	New(&buf).Error("boom", nil)
	if !strings.Contains(buf.String(), "\"SeverityText\":\"ERROR\"") {
		t.Errorf("esperava severidade ERROR, veio: %s", buf.String())
	}
}

func TestLoggerNilWriterDefaultsStdout(t *testing.T) {
	l := New(nil)
	if l.out == nil {
		t.Fatal("writer default não configurado")
	}
}
