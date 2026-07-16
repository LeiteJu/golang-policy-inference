# Requisitos Não Funcionais (NFR)

Este documento consolida os requisitos não funcionais definidos no `README.md`
do case. São os critérios de qualidade e desempenho que o serviço de inferência
deve atender, além do comportamento funcional descrito no contrato.

---

## Performance

O serviço deve suportar:

- **Vazão:** 50 RPS (requisições por segundo).
- **Latência:** P90 < 30ms.
- **Cold start:** desconsiderado na medição.

### Evidência exigida

Não é necessário um ambiente produtivo, mas a entrega deve incluir **ao menos
uma** das seguintes evidências de desempenho:

- Benchmark, ou
- Teste de carga, ou
- Profiling documentado.

---

## Qualidade esperada

- **Código idiomático Go** — seguir as convenções e o estilo idiomático da
  linguagem.
- **Testes unitários** — cobertura dos comportamentos do serviço.
- **README explicando decisões** — documentação do raciocínio e das escolhas de
  design.
- **Tratamento de erro adequado** — falhas tratadas de forma clara e coerente.
- **Logging básico** — registro mínimo para observabilidade.

---

## Restrições / bibliotecas permitidas

Não é necessário implementar o parser DOT manualmente. É permitido usar
bibliotecas como:

- `gographviz`
- graphviz bindings
- ou equivalente

---

## Forma de entrega

- Repositório Git.
- Instruções de execução.
- Prazo sugerido: 3–5 dias.
