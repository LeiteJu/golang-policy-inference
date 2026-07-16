// Package otellog é um logger estruturado, reutilizável e sem dependências do
// domínio da aplicação. Emite uma linha JSON por evento no formato do
// OpenTelemetry Logs Data Model (Timestamp, SeverityText, Body, Attributes).
//
// Por ser genérico, vive em pkg/ e pode ser reaproveitado por outros serviços.
// Satisfaz estruturalmente qualquer porta de logging com a assinatura
// Info/Error(body string, attrs map[string]any).
package otellog

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// record é a linha de log serializada. Os campos seguem o vocabulário do
// OpenTelemetry: Timestamp, SeverityText, Body e Attributes.
type record struct {
	Timestamp    string         `json:"Timestamp"`
	SeverityText string         `json:"SeverityText"`
	Body         string         `json:"Body"`
	Attributes   map[string]any `json:"Attributes,omitempty"`
}

// Logger escreve logs JSON, uma linha por evento, de forma thread-safe.
type Logger struct {
	mu  sync.Mutex
	out io.Writer
	now func() time.Time
}

// New cria um Logger que escreve em w. Se w for nil, usa os.Stdout.
func New(w io.Writer) *Logger {
	if w == nil {
		w = os.Stdout
	}
	return &Logger{out: w, now: time.Now}
}

// Info emite um log de severidade INFO.
func (l *Logger) Info(body string, attrs map[string]any) {
	l.write("INFO", body, attrs)
}

// Error emite um log de severidade ERROR.
func (l *Logger) Error(body string, attrs map[string]any) {
	l.write("ERROR", body, attrs)
}

func (l *Logger) write(severity, body string, attrs map[string]any) {
	rec := record{
		Timestamp:    l.now().UTC().Format(time.RFC3339Nano),
		SeverityText: severity,
		Body:         body,
		Attributes:   attrs,
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return // logging nunca deve derrubar o fluxo principal
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(line, '\n'))
}
