// Package eval implementa a porta ports.Evaluator avaliando expressões
// booleanas com a biblioteca padrão (go/parser + go/ast).
//
// A sintaxe das condições (age>=18 && score>700) é um subconjunto válido de
// expressões Go, então reaproveitamos o parser da stdlib em vez de adicionar
// uma dependência. A AST resultante é detalhe deste adapter e nunca vaza para
// o domínio.
package eval

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"

	"policyinference/internal/domain"
	"policyinference/internal/ports"
)

// Evaluator avalia condições contra um conjunto de fatos.
type Evaluator struct{}

// New devolve um Evaluator pronto para uso.
func New() *Evaluator { return &Evaluator{} }

var _ ports.Evaluator = (*Evaluator)(nil)

// Eval parseia e avalia a condição, devolvendo seu valor booleano.
//
// Qualquer sintaxe inválida, tipo incompatível, variável ausente ou expressão
// que não resulte em booleano vira domain.ErrInvalidCond (mapeado para 422).
func (e *Evaluator) Eval(cond string, facts domain.Facts) (bool, error) {
	expr, err := parser.ParseExpr(cond)
	if err != nil {
		return false, fmt.Errorf("%w: %v", domain.ErrInvalidCond, err)
	}

	v, err := evalExpr(expr, facts)
	if err != nil {
		return false, err
	}

	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("%w: expressão não resulta em booleano", domain.ErrInvalidCond)
	}
	return b, nil
}

// evalExpr avalia recursivamente um nó da AST, devolvendo um valor tipado
// (bool, float64 ou string).
func evalExpr(expr ast.Expr, facts domain.Facts) (any, error) {
	switch node := expr.(type) {
	case *ast.ParenExpr:
		return evalExpr(node.X, facts)
	case *ast.BinaryExpr:
		return evalBinary(node, facts)
	case *ast.UnaryExpr:
		return evalUnary(node, facts)
	case *ast.Ident:
		return evalIdent(node, facts)
	case *ast.BasicLit:
		return evalLiteral(node)
	default:
		return nil, fmt.Errorf("%w: construção não suportada", domain.ErrInvalidCond)
	}
}

// evalBinary trata operadores lógicos (&&, ||) e de comparação.
func evalBinary(node *ast.BinaryExpr, facts domain.Facts) (any, error) {
	switch node.Op {
	case token.LAND, token.LOR:
		return evalLogical(node, facts)
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return evalComparison(node, facts)
	default:
		return nil, fmt.Errorf("%w: operador %q não suportado", domain.ErrInvalidCond, node.Op.String())
	}
}

// evalLogical avalia && e || com curto-circuito, exigindo operandos booleanos.
func evalLogical(node *ast.BinaryExpr, facts domain.Facts) (any, error) {
	left, err := evalBool(node.X, facts)
	if err != nil {
		return nil, err
	}
	if node.Op == token.LAND && !left {
		return false, nil
	}
	if node.Op == token.LOR && left {
		return true, nil
	}
	return evalBool(node.Y, facts)
}

// evalComparison avalia os operadores relacionais.
func evalComparison(node *ast.BinaryExpr, facts domain.Facts) (any, error) {
	left, err := evalExpr(node.X, facts)
	if err != nil {
		return nil, err
	}
	right, err := evalExpr(node.Y, facts)
	if err != nil {
		return nil, err
	}

	switch node.Op {
	case token.EQL:
		return equal(left, right)
	case token.NEQ:
		eq, err := equal(left, right)
		return !eq, err
	default:
		return ordered(node.Op, left, right)
	}
}

// equal compara igualdade exigindo o mesmo tipo nos dois lados.
func equal(left, right any) (bool, error) {
	switch l := left.(type) {
	case float64:
		if r, ok := right.(float64); ok {
			return l == r, nil
		}
	case string:
		if r, ok := right.(string); ok {
			return l == r, nil
		}
	case bool:
		if r, ok := right.(bool); ok {
			return l == r, nil
		}
	}
	return false, fmt.Errorf("%w: tipos incompatíveis na comparação", domain.ErrInvalidCond)
}

// ordered avalia <, <=, >, >= — apenas para números.
func ordered(op token.Token, left, right any) (bool, error) {
	l, lok := left.(float64)
	r, rok := right.(float64)
	if !lok || !rok {
		return false, fmt.Errorf("%w: ordenação exige operandos numéricos", domain.ErrInvalidCond)
	}
	switch op {
	case token.LSS:
		return l < r, nil
	case token.LEQ:
		return l <= r, nil
	case token.GTR:
		return l > r, nil
	case token.GEQ:
		return l >= r, nil
	default:
		return false, fmt.Errorf("%w: operador de ordenação inválido", domain.ErrInvalidCond)
	}
}

// evalUnary trata negação booleana (!) e sinal negativo (-) em números.
func evalUnary(node *ast.UnaryExpr, facts domain.Facts) (any, error) {
	switch node.Op {
	case token.NOT:
		b, err := evalBool(node.X, facts)
		if err != nil {
			return nil, err
		}
		return !b, nil
	case token.SUB:
		v, err := evalExpr(node.X, facts)
		if err != nil {
			return nil, err
		}
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("%w: sinal negativo exige número", domain.ErrInvalidCond)
		}
		return -f, nil
	default:
		return nil, fmt.Errorf("%w: operador unário %q não suportado", domain.ErrInvalidCond, node.Op.String())
	}
}

// evalIdent resolve um identificador: os literais true/false, ou uma variável
// buscada nos fatos.
func evalIdent(node *ast.Ident, facts domain.Facts) (any, error) {
	switch node.Name {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	v, ok := facts[node.Name]
	if !ok {
		return nil, fmt.Errorf("%w: variável %q ausente nos fatos", domain.ErrInvalidCond, node.Name)
	}
	return normalize(v)
}

// evalLiteral converte um literal (número ou string) em valor tipado.
func evalLiteral(node *ast.BasicLit) (any, error) {
	switch node.Kind {
	case token.INT, token.FLOAT:
		f, err := strconv.ParseFloat(node.Value, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: número inválido %q", domain.ErrInvalidCond, node.Value)
		}
		return f, nil
	case token.STRING:
		s, err := strconv.Unquote(node.Value)
		if err != nil {
			return nil, fmt.Errorf("%w: string inválida %q", domain.ErrInvalidCond, node.Value)
		}
		return s, nil
	default:
		return nil, fmt.Errorf("%w: literal não suportado", domain.ErrInvalidCond)
	}
}

// evalBool avalia uma subexpressão exigindo resultado booleano.
func evalBool(expr ast.Expr, facts domain.Facts) (bool, error) {
	v, err := evalExpr(expr, facts)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, fmt.Errorf("%w: esperava operando booleano", domain.ErrInvalidCond)
	}
	return b, nil
}

// normalize uniformiza os valores vindos dos fatos para os tipos internos
// (bool, float64, string). Números JSON chegam como float64; inteiros nativos
// e strings booleanas/numéricas também são acomodados de forma defensiva.
func normalize(v any) (any, error) {
	switch t := v.(type) {
	case bool:
		return t, nil
	case float64:
		return t, nil
	case float32:
		return float64(t), nil
	case int:
		return float64(t), nil
	case int64:
		return float64(t), nil
	case string:
		return t, nil
	case nil:
		return nil, fmt.Errorf("%w: valor nulo nos fatos", domain.ErrInvalidCond)
	default:
		return nil, fmt.Errorf("%w: tipo de fato não suportado (%s)", domain.ErrInvalidCond, strings.TrimSpace(fmt.Sprintf("%T", v)))
	}
}
