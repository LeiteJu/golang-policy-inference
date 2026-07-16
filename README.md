# Serviço de Inferência de Políticas (Go)

Serviço HTTP que infere **políticas declarativas** representadas como grafos
direcionados (DAGs) descritos em **Graphviz DOT**. Cada requisição recebe uma
política e um conjunto de variáveis de entrada, percorre o grafo avaliando as
condições e devolve as variáveis enriquecidas.

- **Nós** representam atribuições de variáveis (`result`).
- **Arestas** representam condições lógicas (`cond`).
- A execução é **determinística**: segue um único caminho a partir do nó
  `start`, escolhendo sempre a primeira condição verdadeira.

---

## Estrutura do repositório

```
.
├── docs/     # Documentação de design (contrato, arquitetura, decisões, NFRs)
├── src/      # Código-fonte Go (arquitetura hexagonal) + Dockerfile
└── load/     # Teste de carga com Bombardier
```

### `src/` — layout hexagonal

```
src/
├── cmd/server/          # Ponto de entrada (wiring + servidor HTTP, porta 8080)
├── internal/
│   ├── domain/          # Entidades e regras: Graph, Node, Edge, Facts, Inference, erros
│   ├── ports/           # Interfaces (InferenceService, Parser, Evaluator, IDGenerator, Logger)
│   ├── services/        # Engine — serviço de aplicação que orquestra o domínio
│   └── adapter/
│       ├── dotparser/   # Parser DOT (gographviz)     -> ports.Parser
│       ├── eval/        # Avaliador de condições (go/ast) -> ports.Evaluator
│       ├── idgen/        # Gerador de id (UUID v7)     -> ports.IDGenerator
│       └── httpapi/     # Adapter de entrada (Gin)     -> aciona ports.InferenceService
├── pkg/otellog/         # Logger estruturado JSON (OpenTelemetry), reutilizável
└── Dockerfile           # Build multistage (golang-alpine -> alpine)
```

---

## Documentação (`docs/`)

Toda a razão de design está documentada em `docs/`. Comece por aqui:

| Documento | Conteúdo |
|-----------|----------|
| [`docs/contracts.md`](docs/contracts.md) | **Contrato da API.** Endpoint `POST /v1/inferences`, formato de requisição/resposta, semântica do modelo DOT (nós, arestas, `start`, operadores) e a taxonomia de erros HTTP. |
| [`docs/architecture.md`](docs/architecture.md) | **Arquitetura de software.** Modelagem hexagonal (ports & adapters), entidades de domínio, portas, adapters e diagramas UML (componentes, classes e sequência) em Mermaid. |
| [`docs/decision-records.md`](docs/decision-records.md) | **Registro de decisões (D-001…D-016).** Cada escolha que diverge do enunciado ou o aprimora, com o porquê. |
| [`docs/nfr.md`](docs/nfr.md) | **Requisitos não funcionais.** Metas de performance (50 RPS, P90 < 30ms), qualidade esperada e restrições. |
| [`docs/case.md`](docs/case.md) | **Enunciado original do desafio**, preservado como referência. |

### Decisões de destaque

Resumo das decisões mais relevantes (detalhes em `docs/decision-records.md`):

- **D-001/D-002** — endpoint versionado e recurso no plural: `POST /v1/inferences`.
- **D-003/D-004** — taxonomia de status (`400` malformado, `422` inválido
  semanticamente, `405` método, `500` inesperado) e corpo de erro padronizado
  `{"error": "..."}`.
- **D-005** — no `output`, a variável inferida sobrescreve a de entrada homônima.
- **D-006** — logging estruturado em JSON no formato OpenTelemetry.
- **D-007** — Go **1.26.5**.
- **D-008** — id de inferência em **UUID v7** (ordenável por tempo).
- **D-009** — empacotamento Docker multistage sobre Alpine.
- **D-010** — sem autenticação/autorização (fora do escopo do case).
- **D-011/D-012** — arquitetura hexagonal com Gin no adapter de entrada.
- **D-013** — cobertura mínima de testes de 90%.
- **D-014** — avaliação preguiçosa: só arestas visitadas têm a `cond` avaliada.
- **D-015** — porta **8080** (configurável via env `PORT`).
- **D-016** — `inference_id` (UUID v7) retornado na resposta, como campo irmão de `output`.

---

## API

`POST /v1/inferences` — detalhes completos em [`docs/contracts.md`](docs/contracts.md).

Requisição:

```json
{
  "policy_dot": "digraph { start [result=\"\"]; ok [result=\"approved=true\"]; no [result=\"approved=false\"]; start -> ok [cond=\"age>=18\"]; start -> no [cond=\"age<18\"]; }",
  "input": { "age": 20 }
}
```

Resposta:

```json
{
  "inference_id": "019f68ad-afae-733b-9ad0-075a2f252192",
  "output": { "age": 20, "approved": true }
}
```

---

## Como executar

Pré-requisito: **Go 1.26.5** (ver D-007).

### Local

```bash
# dentro de src/
go run ./cmd/server
# serviço em http://localhost:8080  (ou a porta em $PORT)
```

Exemplo de chamada (Linux/macOS, bash + curl):

```bash
curl -X POST http://localhost:8080/v1/inferences \
  -H "Content-Type: application/json" \
  -d '{"policy_dot":"digraph { start [result=\"\"]; ok [result=\"approved=true\"]; no [result=\"approved=false\"]; start -> ok [cond=\"age>=18\"]; start -> no [cond=\"age<18\"]; }","input":{"age":20}}'
```

No **Windows PowerShell**, `curl` é um alias de `Invoke-WebRequest` e não aceita
`-X`/`-H`/`-d` — use `Invoke-RestMethod`:

```powershell
$body = '{"policy_dot":"digraph { start [result=\"\"]; ok [result=\"approved=true\"]; no [result=\"approved=false\"]; start -> ok [cond=\"age>=18\"]; start -> no [cond=\"age<18\"]; }","input":{"age":20}}'
Invoke-RestMethod -Uri http://localhost:8080/v1/inferences -Method Post -ContentType 'application/json' -Body $body
```

Alternativa com o curl real (`curl.exe`) no Windows: passe o corpo por arquivo
para evitar problemas de aspas (há um `load/payload.json` pronto):

```powershell
curl.exe -s -X POST http://localhost:8080/v1/inferences -H "Content-Type: application/json" -d "@load/payload.json"
```

Resposta esperada (o `inference_id` é um UUID v7 para rastreamento — D-008/D-016):

```json
{
  "inference_id": "018f9c3a-1b2c-7def-8a1b-2c3d4e5f6a7b",
  "output": { "age": 20, "approved": true }
}
```

### Docker

```bash
# dentro de src/
docker build -t policy-inference .
docker run --rm -p 8080:8080 policy-inference
```

### Testes

```bash
# dentro de src/
go test ./... -cover
```

Cobertura atual (meta ≥ 90% — D-013):  **92%**.

---

## Observabilidade (logs)

O serviço emite **logs estruturados em JSON**, uma linha por evento (JSON Lines),
no formato do OpenTelemetry Logs Data Model (D-006). Cada linha tem os campos
`Timestamp`, `SeverityText`, `Body` e `Attributes`. Em `Attributes`:

- `code.filepath` — origem do log (arquivo que o emitiu).
- `inference_id` — UUID v7 da execução, que **correlaciona** o log com o campo
  `inference_id` da resposta (D-008/D-016), permitindo rastreamento ponta a ponta.

Exemplo da saída ao subir o serviço e processar uma inferência:

```json
{"Timestamp":"2026-07-16T02:15:41.162865Z","SeverityText":"INFO","Body":"server starting","Attributes":{"addr":":8080","code.filepath":"main.go"}}
{"Timestamp":"2026-07-16T02:16:02.8557884Z","SeverityText":"INFO","Body":"inference completed","Attributes":{"code.filepath":"handler.go","inference_id":"019f68b5-a627-7c07-b244-1b428f37c7d8"}}
```

Falhas são registradas com `SeverityText: "ERROR"` e incluem o motivo em
`Attributes.error` (e o `status` HTTP no caso do handler).

---

## Performance

Duas evidências acompanham a entrega (o `nfr.md` exige ao menos uma).

### 1. Benchmark (server-side, isolado)

`internal/services/engine_bench_test.go` mede o caminho completo de inferência
(parse DOT + avaliação + travessia) sem rede:

```bash
# dentro de src/
go test -bench=BenchmarkInfer -benchmem ./internal/services
```

Resultado (Intel i7-1360P):

```
BenchmarkInfer-16    25760    46306 ns/op    17944 B/op    322 allocs/op
```

Ou seja, o núcleo processa uma inferência em **~0,046 ms**. O CPU profile mostra
que o custo é dominado pelo parse do DOT (gographviz) e pelas alocações
associadas — nada relevante frente ao alvo de 30ms.

### 2. Teste de carga (`load/`)

O teste de carga usa **[Bombardier](https://github.com/codesenberg/bombardier)**
— um gerador de carga nativo em Go, sem o overhead de runtime que infla a
latência medida.

```
load/
├── payload.json        # corpo da requisição (cenário de exemplo)
└── run_load_test.ps1   # orquestra: instala o bombardier, sobe a API,
                         # dispara a carga e valida o P95 contra 30ms
```

Execução (PowerShell, Windows):

```powershell
# dentro de load/
.\run_load_test.ps1                                   # 50 RPS por 30s
.\run_load_test.ps1 -Connections 50 -Rate 50 -Duration 1m -Port 8080
```

O script compila e sobe a API, dispara a carga contra `POST /v1/inferences`,
imprime a distribuição de latência, valida o **P95 < 30ms** e derruba a API ao
final.

#### Resultado medido (50 RPS)

```
Reqs/sec        50.26
Latency         1.46ms (média)
Latency Distribution
   50%   1.33ms
   90%   1.98ms
   95%   2.45ms
   99%   3.23ms
HTTP codes: 2xx - 501, 5xx - 0
```

**P95 = 2,45 ms**, contra o alvo de 30 ms — folga de mais de 10x, atendendo
plenamente ao NFR de performance.

#### Nota sobre a medição

A primeira medição foi feita com **Locust** (Python) e reportou P95 ≈ **80 ms**.
Investigando com o benchmark acima (0,046 ms server-side), ficou claro que o
serviço não era o gargalo: os 80 ms vinham do próprio gerador de carga — Python
com GIL, rodando na mesma máquina que a API e competindo por CPU. A troca para o
Bombardier (nativo) confirmou a latência real (2,45 ms). Fica a lição: ao
avaliar performance, questione primeiro a confiabilidade do instrumento de
medição.

---

## Semântica do modelo DOT (resumo)

- O nó **`start`** é sempre o ponto de entrada.
- Atributo de nó **`result`**: atribuições no formato `key=value,key2=value2`.
- Atributo de aresta **`cond`**: expressão booleana.
- Operadores suportados: `== != > < >= <=` e `&& ||`, sobre `string`, `number`
  e `boolean` (sem operadores aritméticos).
- Execução: inicia em `start`, segue a primeira aresta com condição verdadeira,
  aplica o `result` do nó visitado e repete até não haver aresta válida ou
  atingir uma folha.

A referência completa está em [`docs/contracts.md`](docs/contracts.md).
