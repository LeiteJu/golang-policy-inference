package domain

import (
	"errors"
	"testing"
)

func graphWith(nodes []string, edges map[string][]Edge) *Graph {
	g := &Graph{Nodes: map[string]Node{}, Edges: edges}
	for _, n := range nodes {
		g.Nodes[n] = Node{Name: n}
	}
	return g
}

func TestValidateOK(t *testing.T) {
	g := graphWith([]string{"start", "a"}, map[string][]Edge{
		"start": {{To: "a", Cond: "x>1"}},
	})
	if err := g.Validate(); err != nil {
		t.Fatalf("esperava válido, veio: %v", err)
	}
}

func TestValidateNoStart(t *testing.T) {
	g := graphWith([]string{"a", "b"}, map[string][]Edge{})
	if err := g.Validate(); !errors.Is(err, ErrNoStartNode) {
		t.Fatalf("esperava ErrNoStartNode, veio: %v", err)
	}
}

func TestValidateDanglingEdge(t *testing.T) {
	g := graphWith([]string{"start"}, map[string][]Edge{
		"start": {{To: "inexistente"}},
	})
	if err := g.Validate(); !errors.Is(err, ErrDanglingEdge) {
		t.Fatalf("esperava ErrDanglingEdge, veio: %v", err)
	}
}

func TestValidateCycle(t *testing.T) {
	g := graphWith([]string{"start", "a", "b"}, map[string][]Edge{
		"start": {{To: "a"}},
		"a":     {{To: "b"}},
		"b":     {{To: "a"}}, // ciclo a -> b -> a
	})
	if err := g.Validate(); !errors.Is(err, ErrCycle) {
		t.Fatalf("esperava ErrCycle, veio: %v", err)
	}
}

func TestValidateSelfLoopIsCycle(t *testing.T) {
	g := graphWith([]string{"start"}, map[string][]Edge{
		"start": {{To: "start"}},
	})
	if err := g.Validate(); !errors.Is(err, ErrCycle) {
		t.Fatalf("esperava ErrCycle no self-loop, veio: %v", err)
	}
}
