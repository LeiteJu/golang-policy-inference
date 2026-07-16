package services

import (
	"errors"
	"testing"

	"policyinference/internal/domain"
)

// --- Fakes das portas driven ---

type fakeParser struct {
	graph *domain.Graph
	err   error
}

func (f fakeParser) Parse(string) (*domain.Graph, error) { return f.graph, f.err }

type fakeIDGen struct{ id string }

func (f fakeIDGen) NewID() string { return f.id }

// fakeEvaluator registra quais condições foram avaliadas e devolve o resultado
// pré-programado por condição, permitindo verificar a avaliação preguiçosa.
type fakeEvaluator struct {
	results   map[string]bool
	err       error
	evaluated []string
}

func (f *fakeEvaluator) Eval(cond string, _ domain.Facts) (bool, error) {
	f.evaluated = append(f.evaluated, cond)
	if f.err != nil {
		return false, f.err
	}
	return f.results[cond], nil
}

func newGraph() *domain.Graph {
	return &domain.Graph{
		Nodes: map[string]domain.Node{
			"start":    {Name: "start", Result: domain.Facts{}},
			"approved": {Name: "approved", Result: domain.Facts{"approved": true, "segment": "prime"}},
			"rejected": {Name: "rejected", Result: domain.Facts{"approved": false}},
		},
		Edges: map[string][]domain.Edge{
			"start": {
				{To: "approved", Cond: "age>=18"},
				{To: "rejected", Cond: "age<18"},
			},
		},
	}
}

func TestInferSuccess(t *testing.T) {
	ev := &fakeEvaluator{results: map[string]bool{"age>=18": true}}
	eng := NewEngine(fakeParser{graph: newGraph()}, ev, fakeIDGen{id: "id-1"})

	inf, err := eng.Infer("dot", domain.Facts{"age": 20.0})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if inf.ID != "id-1" {
		t.Errorf("id esperado id-1, veio %q", inf.ID)
	}
	if inf.Output["approved"] != true || inf.Output["segment"] != "prime" {
		t.Errorf("output não enriquecido corretamente: %v", inf.Output)
	}
	if inf.Output["age"] != 20.0 {
		t.Errorf("input não preservado no output: %v", inf.Output["age"])
	}
}

func TestInferLazyEvaluation(t *testing.T) {
	ev := &fakeEvaluator{results: map[string]bool{"age>=18": true}}
	eng := NewEngine(fakeParser{graph: newGraph()}, ev, fakeIDGen{id: "x"})

	if _, err := eng.Infer("dot", domain.Facts{"age": 20.0}); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	// A primeira aresta já é verdadeira: a segunda cond NÃO deve ser avaliada.
	if len(ev.evaluated) != 1 || ev.evaluated[0] != "age>=18" {
		t.Fatalf("avaliação não foi preguiçosa: %v", ev.evaluated)
	}
}

func TestInferNoEnrichment(t *testing.T) {
	// Nenhuma aresta verdadeira: output deve igualar o input.
	ev := &fakeEvaluator{results: map[string]bool{}}
	eng := NewEngine(fakeParser{graph: newGraph()}, ev, fakeIDGen{id: "x"})

	inf, err := eng.Infer("dot", domain.Facts{"age": 20.0})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(inf.Output) != 1 || inf.Output["age"] != 20.0 {
		t.Errorf("esperava output == input, veio: %v", inf.Output)
	}
}

func TestInferParserError(t *testing.T) {
	eng := NewEngine(fakeParser{err: domain.ErrInvalidDOT}, &fakeEvaluator{}, fakeIDGen{})
	if _, err := eng.Infer("dot", nil); !errors.Is(err, domain.ErrInvalidDOT) {
		t.Fatalf("esperava ErrInvalidDOT, veio: %v", err)
	}
}

func TestInferValidationError(t *testing.T) {
	g := &domain.Graph{Nodes: map[string]domain.Node{"a": {Name: "a"}}, Edges: map[string][]domain.Edge{}}
	eng := NewEngine(fakeParser{graph: g}, &fakeEvaluator{}, fakeIDGen{})
	if _, err := eng.Infer("dot", nil); !errors.Is(err, domain.ErrNoStartNode) {
		t.Fatalf("esperava ErrNoStartNode, veio: %v", err)
	}
}

func TestInferEvaluatorError(t *testing.T) {
	ev := &fakeEvaluator{err: domain.ErrInvalidCond}
	eng := NewEngine(fakeParser{graph: newGraph()}, ev, fakeIDGen{})
	if _, err := eng.Infer("dot", domain.Facts{"age": 20.0}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestInferUnconditionalEdge(t *testing.T) {
	g := &domain.Graph{
		Nodes: map[string]domain.Node{
			"start": {Name: "start", Result: domain.Facts{}},
			"leaf":  {Name: "leaf", Result: domain.Facts{"done": true}},
		},
		Edges: map[string][]domain.Edge{
			"start": {{To: "leaf", Cond: ""}}, // cond vazia = transição incondicional
		},
	}
	ev := &fakeEvaluator{results: map[string]bool{}}
	eng := NewEngine(fakeParser{graph: g}, ev, fakeIDGen{id: "x"})

	inf, err := eng.Infer("dot", domain.Facts{})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if inf.Output["done"] != true {
		t.Errorf("aresta incondicional não seguida: %v", inf.Output)
	}
	if len(ev.evaluated) != 0 {
		t.Errorf("cond vazia não deveria acionar o evaluator: %v", ev.evaluated)
	}
}
