package dotparser

import (
	"errors"
	"testing"

	"policyinference/internal/domain"
)

func TestParseValid(t *testing.T) {
	dot := `digraph {
		start [result=""]
		approved [result="approved=true,segment=prime"]
		rejected [result="approved=false"]
		start -> approved [cond="age>=18 && score>700"]
		start -> rejected [cond="age<18"]
	}`

	g, err := New().Parse(dot)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if _, ok := g.Nodes["start"]; !ok {
		t.Fatal("nó start ausente")
	}

	approved := g.Nodes["approved"]
	if approved.Result["approved"] != true {
		t.Errorf("result bool não coercido: %v", approved.Result["approved"])
	}
	if approved.Result["segment"] != "prime" {
		t.Errorf("result string incorreto: %v", approved.Result["segment"])
	}

	// A ordem das arestas de saída deve ser preservada.
	edges := g.Edges["start"]
	if len(edges) != 2 {
		t.Fatalf("esperava 2 arestas, veio %d", len(edges))
	}
	if edges[0].To != "approved" || edges[0].Cond != "age>=18 && score>700" {
		t.Errorf("primeira aresta incorreta: %+v", edges[0])
	}
}

func TestParseNumericResult(t *testing.T) {
	dot := `digraph { start [result="limit=1000.5"]; }`
	g, err := New().Parse(dot)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if g.Nodes["start"].Result["limit"] != 1000.5 {
		t.Errorf("valor numérico não coercido: %#v", g.Nodes["start"].Result["limit"])
	}
}

func TestParseInvalidDOT(t *testing.T) {
	_, err := New().Parse("isto não é dot {{{")
	if !errors.Is(err, domain.ErrInvalidDOT) {
		t.Fatalf("esperava ErrInvalidDOT, veio: %v", err)
	}
}

func TestParseEmptyResultIgnored(t *testing.T) {
	dot := `digraph { start [result=""]; a [result="x=1"]; start -> a [cond="y>0"]; }`
	g, err := New().Parse(dot)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(g.Nodes["start"].Result) != 0 {
		t.Errorf("result vazio deveria gerar Facts vazio: %v", g.Nodes["start"].Result)
	}
}

func TestParseMalformedResultPairs(t *testing.T) {
	// pares malformados (sem '=' ou com chave vazia) devem ser ignorados
	dot := `digraph { start [result="a=1,malformed,=2,b=2"]; }`
	g, err := New().Parse(dot)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	res := g.Nodes["start"].Result
	if res["a"] != 1.0 || res["b"] != 2.0 {
		t.Errorf("pares válidos não parseados: %v", res)
	}
	if len(res) != 2 {
		t.Errorf("pares malformados não foram ignorados: %v", res)
	}
}

func TestParseWithSubgraphAndGraphAttr(t *testing.T) {
	// exercita os caminhos de graph attribute e subgraph do analisador
	dot := `digraph { rankdir=LR; subgraph cluster0 { start [result="x=1"]; a [result="y=2"]; start -> a [cond="x==1"]; } }`
	g, err := New().Parse(dot)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if _, ok := g.Nodes["start"]; !ok {
		t.Error("nó start dentro do subgraph não capturado")
	}
	if len(g.Edges["start"]) != 1 {
		t.Errorf("aresta dentro do subgraph não capturada: %v", g.Edges["start"])
	}
}

func TestSinkNoOpMethods(t *testing.T) {
	s := newSink()
	if err := s.SetStrict(true); err != nil {
		t.Error(err)
	}
	if err := s.SetDir(true); err != nil {
		t.Error(err)
	}
	if err := s.SetName("g"); err != nil {
		t.Error(err)
	}
	if err := s.AddAttr("g", "rankdir", "LR"); err != nil {
		t.Error(err)
	}
	if err := s.AddSubGraph("g", "sub", nil); err != nil {
		t.Error(err)
	}
	if s.String() != "" {
		t.Error("String() deveria ser vazio")
	}
}
