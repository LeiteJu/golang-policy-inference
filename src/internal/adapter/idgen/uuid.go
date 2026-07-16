// Package idgen implementa a porta ports.IDGenerator gerando UUID v7.
package idgen

import (
	"github.com/google/uuid"

	"policyinference/internal/ports"
)

// Generator produz identificadores de inferência no formato UUID v7.
//
// O UUID v7 é ordenável por tempo (os bits mais significativos derivam de um
// timestamp), combinando unicidade global com ordenação cronológica — útil
// para correlacionar logs (ver D-008).
type Generator struct {
	// newV7 é injetável para permitir testar o caminho de fallback. Em produção
	// aponta para uuid.NewV7.
	newV7 func() (uuid.UUID, error)
	// fallback gera um id alternativo quando a fonte primária falha.
	fallback func() string
}

// New devolve um Generator pronto para uso.
func New() *Generator {
	return &Generator{
		newV7:    uuid.NewV7,
		fallback: uuid.NewString,
	}
}

var _ ports.IDGenerator = (*Generator)(nil)

// NewID gera um novo identificador. Em caso de falha na fonte de entropia
// (raríssimo), recorre ao fallback (UUID v4) para nunca devolver id vazio.
func (g *Generator) NewID() string {
	id, err := g.newV7()
	if err != nil {
		return g.fallback()
	}
	return id.String()
}
