package domain

import "errors"

// Erros sentinela do domínio. O adapter HTTP ramifica com errors.Is para
// escolher o status HTTP (ver D-003 em docs/decision-records.md):
//
//	ErrInvalidDOT   -> 400 Bad Request
//	ErrNoStartNode  -> 422 Unprocessable Entity
//	ErrInvalidCond  -> 422 Unprocessable Entity
//	ErrDanglingEdge -> 422 Unprocessable Entity
//	ErrCycle        -> 422 Unprocessable Entity
var (
	// ErrInvalidDOT indica que a política DOT não pôde ser interpretada.
	ErrInvalidDOT = errors.New("dot inválido")
	// ErrNoStartNode indica ausência do nó de entrada 'start'.
	ErrNoStartNode = errors.New("política sem nó 'start'")
	// ErrInvalidCond indica condição com sintaxe/semântica inválida.
	ErrInvalidCond = errors.New("condição com sintaxe inválida")
	// ErrDanglingEdge indica aresta apontando para nó inexistente.
	ErrDanglingEdge = errors.New("aresta aponta para nó inexistente")
	// ErrCycle indica ciclo no grafo (esperava-se um DAG).
	ErrCycle = errors.New("ciclo detectado (esperado DAG)")
)
