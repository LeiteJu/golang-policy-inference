// Package services contém os serviços de aplicação que orquestram o domínio
// através das portas. O Engine implementa a porta driving ports.InferenceService.
package services

import (
	"policyinference/internal/domain"
	"policyinference/internal/ports"
)

// Engine é o serviço de aplicação da inferência: compõe as portas driven
// (Parser, Evaluator, IDGenerator) para satisfazer a porta driving
// ports.InferenceService.
//
// É uma função pura no sentido de domínio: sem I/O, sem estado externo. Não
// recebe context.Context porque não realiza trabalho cancelável (o
// processamento é CPU-bound e sub-30ms). A correlação por request id e o
// logging são responsabilidade do adapter de transporte.
type Engine struct {
	parser    ports.Parser
	evaluator ports.Evaluator
	idgen     ports.IDGenerator
}

// NewEngine injeta as portas driven e devolve o serviço.
func NewEngine(parser ports.Parser, evaluator ports.Evaluator, idgen ports.IDGenerator) *Engine {
	return &Engine{parser: parser, evaluator: evaluator, idgen: idgen}
}

// Garante em tempo de compilação que Engine satisfaz a porta driving.
var _ ports.InferenceService = (*Engine)(nil)

// Infer executa a inferência: parseia e valida a política, percorre o grafo a
// partir de 'start' seguindo a primeira condição verdadeira, e devolve os
// fatos enriquecidos.
func (e *Engine) Infer(policyDOT string, input domain.Facts) (domain.Inference, error) {
	graph, err := e.parser.Parse(policyDOT)
	if err != nil {
		return domain.Inference{}, err
	}
	if err := graph.Validate(); err != nil {
		return domain.Inference{}, err
	}

	output, err := e.traverse(graph, input)
	if err != nil {
		return domain.Inference{}, err
	}

	return domain.Inference{
		ID:     e.idgen.NewID(),
		Input:  input,
		Output: output,
	}, nil
}

// traverse percorre o grafo a partir de 'start'. Clona o input uma única vez e
// muta a cópia in-place ao aplicar o Result de cada nó visitado.
//
// A avaliação de condições é PREGUIÇOSA (D-014): só as arestas efetivamente
// visitadas têm sua cond avaliada, parando na primeira verdadeira. O grafo já
// foi validado como acíclico, então a travessia termina; ainda assim há um
// limite de segurança igual ao número de nós.
func (e *Engine) traverse(graph *domain.Graph, input domain.Facts) (domain.Facts, error) {
	facts := input.Clone()

	current := domain.StartNode
	facts.Apply(graph.Nodes[current].Result)

	maxSteps := len(graph.Nodes)
	for step := 0; step < maxSteps; step++ {
		next, found, err := e.firstTrueEdge(graph.Edges[current], facts)
		if err != nil {
			return nil, err
		}
		if !found {
			break // nenhuma aresta válida a seguir: fim da execução
		}
		current = next.To
		facts.Apply(graph.Nodes[current].Result)
	}

	return facts, nil
}

// firstTrueEdge avalia, na ordem, as arestas de saída e devolve a primeira cuja
// condição é verdadeira. Uma cond vazia é tratada como verdadeira
// (transição incondicional).
func (e *Engine) firstTrueEdge(edges []domain.Edge, facts domain.Facts) (domain.Edge, bool, error) {
	for _, edge := range edges {
		if edge.Cond == "" {
			return edge, true, nil
		}
		ok, err := e.evaluator.Eval(edge.Cond, facts)
		if err != nil {
			return domain.Edge{}, false, err
		}
		if ok {
			return edge, true, nil
		}
	}
	return domain.Edge{}, false, nil
}
