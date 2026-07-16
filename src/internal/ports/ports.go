// Package ports declara as portas da arquitetura hexagonal: interfaces
// definidas em torno do domínio. Os adapters de infraestrutura as implementam
// (portas driven) ou as acionam (porta driving). O núcleo depende apenas
// dessas abstrações, nunca de implementações concretas.
package ports

import "policyinference/internal/domain"

// InferenceService é a porta DRIVING (primária/inbound): o caso de uso exposto
// ao mundo externo. O adapter HTTP depende desta interface.
type InferenceService interface {
	// Infer recebe a política em DOT e as variáveis de entrada, executa a
	// inferência e devolve o resultado enriquecido.
	Infer(policyDOT string, input domain.Facts) (domain.Inference, error)
}

// Parser é a porta DRIVEN que converte a política DOT em um domain.Graph.
type Parser interface {
	Parse(dot string) (*domain.Graph, error)
}

// Evaluator é a porta DRIVEN que avalia uma condição booleana contra os fatos
// atuais. A representação interna da expressão parseada é detalhe do adapter.
type Evaluator interface {
	Eval(cond string, facts domain.Facts) (bool, error)
}

// IDGenerator é a porta DRIVEN que gera o identificador da inferência.
type IDGenerator interface {
	NewID() string
}

// Logger é a porta DRIVEN de logging estruturado (formato OpenTelemetry).
type Logger interface {
	Info(body string, attrs map[string]any)
	Error(body string, attrs map[string]any)
}
