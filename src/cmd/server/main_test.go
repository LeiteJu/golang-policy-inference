package main

import "testing"

func TestPortDefault(t *testing.T) {
	t.Setenv("PORT", "")
	if got := port(); got != defaultPort {
		t.Fatalf("esperava porta padrão %q, veio %q", defaultPort, got)
	}
}

func TestPortFromEnv(t *testing.T) {
	t.Setenv("PORT", "9090")
	if got := port(); got != "9090" {
		t.Fatalf("esperava 9090, veio %q", got)
	}
}
