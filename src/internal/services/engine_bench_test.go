package services_test

import (
	"testing"

	"desafio/internal/adapter/dotparser"
	"desafio/internal/adapter/eval"
	"desafio/internal/adapter/idgen"
	"desafio/internal/domain"
	"desafio/internal/services"
)

// benchPolicy é a política de exemplo do enunciado, com três caminhos.
const benchPolicy = `digraph Policy {
	start [result=""]
	approved [result="approved=true,segment=prime"]
	review [result="approved=false,segment=manual"]
	rejected [result="approved=false"]
	start -> approved [cond="age>=18 && score>700"]
	start -> review   [cond="age>=18 && score<=700"]
	start -> rejected [cond="age<18"]
}`

// BenchmarkInfer mede o caminho completo de inferência com os adapters reais
// (parse DOT + avaliação de condições + travessia), isolando o custo do
// servidor do ruído de rede/cliente do teste de carga.
func BenchmarkInfer(b *testing.B) {
	eng := services.NewEngine(dotparser.New(), eval.New(), idgen.New())
	input := domain.Facts{"age": 25.0, "score": 720.0}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := eng.Infer(benchPolicy, input); err != nil {
			b.Fatal(err)
		}
	}
}
