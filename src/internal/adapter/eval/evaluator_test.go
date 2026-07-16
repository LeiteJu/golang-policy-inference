package eval

import (
	"errors"
	"testing"

	"policyinference/internal/domain"
)

func TestEvalTrueFalseCases(t *testing.T) {
	facts := domain.Facts{
		"age":      25.0,
		"score":    720.0,
		"segment":  "prime",
		"approved": true,
	}
	cases := []struct {
		cond string
		want bool
	}{
		{"age>=18", true},
		{"age<18", false},
		{"age>18 && score>700", true},
		{"age>30 || score>700", true},
		{"age>30 || score<700", false},
		{"segment==\"prime\"", true},
		{"segment!=\"manual\"", true},
		{"approved==true", true},
		{"approved!=false", true},
		{"score<=720", true},
		{"score>720", false},
		{"!(age<18)", true},
		{"score> -1", true},
		{"(age>=18 && score>700) || approved==false", true},
	}
	e := New()
	for _, tc := range cases {
		got, err := e.Eval(tc.cond, facts)
		if err != nil {
			t.Errorf("%q: erro inesperado: %v", tc.cond, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.cond, got, tc.want)
		}
	}
}

func TestEvalInvalidSyntax(t *testing.T) {
	if _, err := New().Eval("age >>", domain.Facts{"age": 1.0}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalMissingVariable(t *testing.T) {
	if _, err := New().Eval("missing>1", domain.Facts{}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond p/ variável ausente, veio: %v", err)
	}
}

func TestEvalTypeMismatchEquality(t *testing.T) {
	facts := domain.Facts{"age": 25.0}
	if _, err := New().Eval("age==\"prime\"", facts); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond em tipos incompatíveis, veio: %v", err)
	}
}

func TestEvalOrderingNonNumber(t *testing.T) {
	facts := domain.Facts{"segment": "prime"}
	if _, err := New().Eval("segment>1", facts); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond em ordenação não numérica, veio: %v", err)
	}
}

func TestEvalNonBooleanResult(t *testing.T) {
	if _, err := New().Eval("age", domain.Facts{"age": 25.0}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond p/ expressão não booleana, veio: %v", err)
	}
}

func TestEvalUnsupportedOperator(t *testing.T) {
	// operador aritmético não é suportado como resultado booleano
	if _, err := New().Eval("age+1", domain.Facts{"age": 25.0}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalNormalizeIntAndFloat32(t *testing.T) {
	// valores não-JSON (int, float32) devem ser normalizados para float64
	facts := domain.Facts{"a": 10, "b": float32(3.5)}
	got, err := New().Eval("a>5 && b<4", facts)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !got {
		t.Error("normalização de int/float32 falhou")
	}
}

func TestEvalNilFactValue(t *testing.T) {
	facts := domain.Facts{"a": nil}
	if _, err := New().Eval("a==true", facts); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond p/ valor nulo, veio: %v", err)
	}
}

func TestEvalUnsupportedConstruction(t *testing.T) {
	// chamada de função não é uma construção suportada
	if _, err := New().Eval("f(1)", domain.Facts{}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalLogicalErrorPropagation(t *testing.T) {
	// erro no operando esquerdo do &&
	if _, err := New().Eval("missing && true", domain.Facts{}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava erro no operando esquerdo, veio: %v", err)
	}
	// erro no operando direito do && (esquerdo verdadeiro, sem curto-circuito)
	if _, err := New().Eval("true && missing", domain.Facts{}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava erro no operando direito, veio: %v", err)
	}
	// operando não booleano em operação lógica
	if _, err := New().Eval("age && true", domain.Facts{"age": 1.0}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond p/ operando não booleano, veio: %v", err)
	}
}

func TestEvalComparisonOperandError(t *testing.T) {
	// erro ao resolver operando de uma igualdade
	if _, err := New().Eval("missing==1", domain.Facts{}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalEqualityTypeMismatchBool(t *testing.T) {
	// bool à esquerda, número à direita
	if _, err := New().Eval("approved==1", domain.Facts{"approved": true}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalUnaryCases(t *testing.T) {
	// NOT sobre operando com erro
	if _, err := New().Eval("!missing", domain.Facts{}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
	// sinal negativo sobre não-número
	if _, err := New().Eval("-segment>0", domain.Facts{"segment": "x"}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
	// operador unário não suportado (+)
	if _, err := New().Eval("+age>0", domain.Facts{"age": 1.0}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalCharLiteralUnsupported(t *testing.T) {
	// literal de caractere não é suportado
	if _, err := New().Eval("segment=='a'", domain.Facts{"segment": "a"}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond, veio: %v", err)
	}
}

func TestEvalNormalizeInt64AndUnsupported(t *testing.T) {
	// int64 deve ser normalizado para float64
	if got, err := New().Eval("a>0", domain.Facts{"a": int64(5)}); err != nil || !got {
		t.Fatalf("normalização de int64 falhou: got=%v err=%v", got, err)
	}
	// tipo não suportado nos fatos
	if _, err := New().Eval("a>0", domain.Facts{"a": []int{1}}); !errors.Is(err, domain.ErrInvalidCond) {
		t.Fatalf("esperava ErrInvalidCond p/ tipo não suportado, veio: %v", err)
	}
}
