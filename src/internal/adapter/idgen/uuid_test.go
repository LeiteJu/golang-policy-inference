package idgen

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestNewIDUnique(t *testing.T) {
	g := New()
	a := g.NewID()
	b := g.NewID()

	if a == "" || b == "" {
		t.Fatal("id não deve ser vazio")
	}
	if a == b {
		t.Fatal("ids consecutivos não deveriam colidir")
	}
	// UUID canônico tem 36 caracteres (8-4-4-4-12).
	if len(a) != 36 {
		t.Fatalf("formato UUID inesperado: %q", a)
	}
}

func TestNewIDFallback(t *testing.T) {
	// Simula falha na fonte primária: o fallback deve ser usado.
	g := &Generator{
		newV7:    func() (uuid.UUID, error) { return uuid.Nil, errors.New("entropia indisponível") },
		fallback: func() string { return "fallback-id" },
	}
	if got := g.NewID(); got != "fallback-id" {
		t.Fatalf("esperava uso do fallback, veio %q", got)
	}
}
