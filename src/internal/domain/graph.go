package domain

// StartNode é o nome do nó de entrada da política. A execução sempre começa
// por ele (semântica definida no enunciado).
const StartNode = "start"

// Graph é o aggregate root do domínio: representa a política declarativa
// inteira como um grafo direcionado (DAG).
type Graph struct {
	// Nodes indexa os nós pelo nome.
	Nodes map[string]Node
	// Edges guarda, por nó de origem, suas arestas de saída.
	// A ORDEM das arestas é significativa: a travessia segue a primeira
	// condição verdadeira.
	Edges map[string][]Edge
}

// Node é um nó do grafo. Ao ser visitado, aplica suas atribuições (Result) ao
// working set de fatos.
type Node struct {
	Name   string
	Result Facts
}

// Edge é uma transição condicional e direcionada entre dois nós.
type Edge struct {
	// To é o nome do nó de destino.
	To string
	// Cond é a expressão booleana crua; a avaliação é delegada ao Evaluator.
	Cond string
}

// Validate faz a validação estrutural eager da política, logo após o parse e
// independentemente do input. Verifica, nesta ordem:
//   - existência do nó 'start'            -> ErrNoStartNode
//   - toda aresta aponta para nó existente -> ErrDanglingEdge
//   - ausência de ciclo (esperado DAG)     -> ErrCycle
//
// Tornar "política válida" uma propriedade determinística da política (não do
// input) mantém o comportamento previsível e é amigável a cache futuro.
func (g *Graph) Validate() error {
	if _, ok := g.Nodes[StartNode]; !ok {
		return ErrNoStartNode
	}

	for _, edges := range g.Edges {
		for _, e := range edges {
			if _, ok := g.Nodes[e.To]; !ok {
				return ErrDanglingEdge
			}
		}
	}

	if g.hasCycle() {
		return ErrCycle
	}
	return nil
}

// hasCycle detecta ciclo por DFS com marcação de três estados
// (branco/cinza/preto). Uma aresta que leva a um nó "cinza" (em processamento
// na pilha atual) indica um ciclo.
func (g *Graph) hasCycle() bool {
	const (
		white = 0 // não visitado
		gray  = 1 // na pilha de recursão atual
		black = 2 // totalmente processado
	)
	color := make(map[string]int, len(g.Nodes))

	var visit func(name string) bool
	visit = func(name string) bool {
		color[name] = gray
		for _, e := range g.Edges[name] {
			switch color[e.To] {
			case gray:
				return true
			case white:
				if visit(e.To) {
					return true
				}
			}
		}
		color[name] = black
		return false
	}

	for name := range g.Nodes {
		if color[name] == white {
			if visit(name) {
				return true
			}
		}
	}
	return false
}
