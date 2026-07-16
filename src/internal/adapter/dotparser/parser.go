// Package dotparser implementa a porta ports.Parser usando a biblioteca
// gographviz para interpretar a política em Graphviz DOT.
package dotparser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/awalterschulze/gographviz"

	"policyinference/internal/domain"
	"policyinference/internal/ports"
)

// Parser adapta o gographviz à porta ports.Parser.
type Parser struct{}

// New devolve um Parser pronto para uso.
func New() *Parser { return &Parser{} }

var _ ports.Parser = (*Parser)(nil)

// Parse interpreta a string DOT e produz um *domain.Graph.
//
// Falhas de parse (DOT malformado) são traduzidas para domain.ErrInvalidDOT,
// mapeado para 400. A validação estrutural semântica (start/ciclo/aresta
// pendente) NÃO é feita aqui — é responsabilidade de Graph.Validate, chamada
// pelo serviço de inferência.
//
// A análise usa um "sink" próprio (implementando gographviz.Interface) em vez
// do Graph padrão da lib. Isso é necessário porque o gographviz valida nomes de
// atributos contra a especificação Graphviz e rejeitaria os atributos
// customizados desta política (result, cond). O sink recebe os atributos como
// map[string]string cru, sem validação.
func (p *Parser) Parse(dot string) (*domain.Graph, error) {
	ast, err := gographviz.ParseString(dot)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidDOT, err)
	}

	s := newSink()
	if err := gographviz.Analyse(ast, s); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidDOT, err)
	}

	return s.toGraph(), nil
}

// sink captura nós e arestas durante a análise do AST. Implementa
// gographviz.Interface; a maioria dos métodos é no-op.
type sink struct {
	// results guarda o valor cru do atributo "result" por nó.
	results map[string]string
	// edges preserva a ORDEM de declaração das arestas de saída por nó de
	// origem — essencial: a travessia segue a primeira condição verdadeira.
	edges map[string][]domain.Edge
}

func newSink() *sink {
	return &sink{
		results: make(map[string]string),
		edges:   make(map[string][]domain.Edge),
	}
}

var _ gographviz.Interface = (*sink)(nil)

// AddNode é chamado tanto para declarações explícitas de nó quanto para
// extremidades de aresta (nós implícitos do DOT). Só sobrescreve o result
// quando o atributo está presente, para que a extremidade de aresta (sem
// result) não apague o result de uma declaração explícita.
func (s *sink) AddNode(_ string, name string, attrs map[string]string) error {
	name = unquote(name)
	if _, ok := s.results[name]; !ok {
		s.results[name] = ""
	}
	if r, ok := attrs["result"]; ok {
		s.results[name] = unquote(r)
	}
	return nil
}

// AddEdge registra a transição, preservando a ordem de declaração.
func (s *sink) AddEdge(src, dst string, _ bool, attrs map[string]string) error {
	src = unquote(src)
	s.edges[src] = append(s.edges[src], domain.Edge{
		To:   unquote(dst),
		Cond: unquote(attrs["cond"]),
	})
	return nil
}

// AddPortEdge delega para AddEdge ignorando as portas (não usadas na política).
func (s *sink) AddPortEdge(src, _ string, dst, _ string, directed bool, attrs map[string]string) error {
	return s.AddEdge(src, dst, directed, attrs)
}

// Métodos restantes da Interface: não relevantes para a política.
func (s *sink) SetStrict(bool) error                                { return nil }
func (s *sink) SetDir(bool) error                                   { return nil }
func (s *sink) SetName(string) error                                { return nil }
func (s *sink) AddAttr(string, string, string) error                { return nil }
func (s *sink) AddSubGraph(string, string, map[string]string) error { return nil }
func (s *sink) String() string                                      { return "" }

// toGraph converte o estado capturado no *domain.Graph.
func (s *sink) toGraph() *domain.Graph {
	g := &domain.Graph{
		Nodes: make(map[string]domain.Node, len(s.results)),
		Edges: s.edges,
	}
	for name, raw := range s.results {
		g.Nodes[name] = domain.Node{Name: name, Result: parseResult(raw)}
	}
	return g
}

// unquote remove as aspas externas que o gographviz mantém nos valores,
// resolvendo também escapes internos (ex.: cond="segment==\"prime\"").
// Valores sem aspas (ou não-parseáveis) são devolvidos como estão.
func unquote(s string) string {
	if unquoted, err := strconv.Unquote(s); err == nil {
		return unquoted
	}
	return s
}

// parseResult converte a string "key=value,key2=value2" nas atribuições do nó
// (domain.Facts). Valores são tipados para casar com o input vindo de JSON:
// booleanos viram bool, numéricos viram float64, o resto permanece string.
func parseResult(raw string) domain.Facts {
	result := domain.Facts{}
	if strings.TrimSpace(raw) == "" {
		return result
	}
	for _, pair := range strings.Split(raw, ",") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		if key == "" {
			continue
		}
		result[key] = coerce(strings.TrimSpace(kv[1]))
	}
	return result
}

// coerce infere o tipo de um valor textual do result.
func coerce(v string) any {
	switch v {
	case "true":
		return true
	case "false":
		return false
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		return f
	}
	return v
}
