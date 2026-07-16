# Arquitetura de Software

Este documento descreve a arquitetura do serviço de inferência de políticas
declarativas (DAGs em Graphviz DOT) usando **arquitetura hexagonal** (ports &
adapters), conforme decidido em `decision-records.md` (D-011).

---

## 1. Visão geral

O serviço é, em essência, uma função pura de aplicação:

```
(policy_dot, input) -> output enriquecido
```

CPU-bound, in-memory, sem I/O e sem estado externo. A arquitetura hexagonal
isola essa lógica de negócio (o **núcleo**) de todo detalhe de infraestrutura
(HTTP, biblioteca de parse DOT, avaliação de expressões, geração de id,
logging).

### Regra de dependência

As dependências apontam sempre **para dentro**: adapters conhecem o núcleo, mas
o núcleo **não** conhece nenhum adapter. O núcleo define **portas**
(interfaces); os adapters as implementam (portas driven) ou as acionam (portas
driving).

```
  driving adapter            NÚCLEO (domínio + aplicação)             driven adapters
 ┌────────────────┐        ┌──────────────────────────────┐        ┌────────────────┐
 │  HTTP (Gin)     │ ─────► │  InferenceService (use case) │ ─────► │  DOT Parser    │
 │  POST /v1/...   │        │  + entidades de domínio      │        │  Evaluator     │
 └────────────────┘  porta │  (Graph, Node, Edge, Facts)  │  portas│  IDGenerator   │
                    driving └──────────────────────────────┘  driven│  Logger        │
                                                                     └────────────────┘
```

---

## 2. Entidades de domínio

O núcleo modela a política como um grafo direcionado (DAG) e o conjunto de
variáveis como fatos que são enriquecidos durante a travessia.

### `Graph` (aggregate root)

Representa a política inteira. Ponto de entrada sempre é o nó de nome `start`.

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `Nodes` | `map[string]Node` | Nós indexados por nome. |
| `Edges` | `map[string][]Edge` | Arestas de saída por nó de origem. **A ordem é significativa** (segue a primeira condição verdadeira). |

### `Node`

Atribuições aplicadas ao ser visitado.

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `Name` | `string` | Identificador do nó dentro do grafo. |
| `Result` | `Facts` | Atribuições aplicadas ao visitar o nó (`key=value,...`). |

### `Edge`

Transição condicional e direcionada entre dois nós.

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `To` | `string` | Nó de destino. |
| `Cond` | `string` | Expressão booleana crua; a avaliação é delegada à porta `Evaluator`. |

### `Facts`

Conjunto de variáveis. Entra como `input` e vai sendo enriquecido durante a
travessia (working set / memória de trabalho do motor de inferência).

| Aspecto | Descrição |
|---------|-----------|
| Tipo | `map[string]any` (valores `string`, `number` ou `boolean`). |
| Precedência | Ao aplicar o `Result` de um nó, a chave inferida **sobrescreve** a de entrada (D-005). |
| Mutação | Clonado uma vez no início; mutado in-place na travessia (hot path). |

### `Inference`

Representa uma execução da inferência (unidade de trabalho / resultado).

| Campo | Tipo | Descrição |
|-------|------|-----------|
| `ID` | `string` | Identificador único, UUID v7 (D-008). |
| `Input` | `Facts` | Variáveis de entrada. |
| `Output` | `Facts` | Variáveis enriquecidas resultantes. |

---

## 3. Portas

Portas são interfaces definidas **no núcleo**. Separam-se em *driving* (quem
aciona o núcleo) e *driven* (o que o núcleo aciona).

### 3.1 Porta driving (primária / inbound)

O caso de uso exposto ao mundo externo. O adapter HTTP depende dela.

```go
// InferenceService é o caso de uso: recebe a política e as variáveis,
// executa a inferência e devolve o resultado enriquecido.
type InferenceService interface {
    Infer(policyDOT string, input Facts) (Inference, error)
}
```

### 3.2 Portas driven (secundárias / outbound)

Implementadas por adapters de infraestrutura; o núcleo só conhece as interfaces.

```go
// Parser converte a política DOT em um Graph de domínio.
type Parser interface {
    Parse(dot string) (*Graph, error)
}

// Evaluator avalia uma condição booleana contra os fatos atuais.
type Evaluator interface {
    Eval(cond string, facts Facts) (bool, error)
}

// IDGenerator gera o identificador da inferência (UUID v7).
type IDGenerator interface {
    NewID() string
}

// Logger emite logs estruturados (formato OpenTelemetry — D-006).
type Logger interface {
    Info(body string, attrs map[string]any)
    Error(body string, attrs map[string]any)
}
```

---

## 4. Adapters

### 4.1 Driving adapter — HTTP (Gin)

- Expõe `POST /v1/inferences` (D-001/D-002) usando **Gin** (D-012).
- Faz o *binding* do JSON de entrada para DTOs (`policy_dot`, `input`) e serializa
  a resposta (`output`).
- Mapeia os erros tipados do núcleo para os status HTTP (D-003):
  `ErrInvalidDOT → 400`; `ErrNoStartNode/ErrInvalidCond/ErrDanglingEdge/ErrCycle → 422`;
  método incorreto `→ 405`; inesperado `→ 500`.
- Os DTOs usam `map[string]any` na borda; a conversão para/de `Facts` acontece
  no handler, mantendo o tipo de domínio fora do transporte.

### 4.2 Driven adapter — Parser DOT

- Implementa a porta `Parser` usando uma biblioteca de parse DOT
  (ex.: `gographviz`), permitido pelo enunciado.
- Traduz a saída da biblioteca para o `Graph` de domínio e roda a validação
  estrutural eager (destinos válidos → `ErrDanglingEdge`; ausência de ciclo →
  `ErrCycle`; presença de `start` → `ErrNoStartNode`).

### 4.3 Driven adapter — Evaluator

- Implementa a porta `Evaluator`, avaliando expressões booleanas
  (`== != > < >= <=`, `&& ||`) sobre `string`, `number` e `boolean`.
- A representação interna da expressão parseada é detalhe do adapter, nunca um
  tipo de domínio.

### 4.4 Driven adapter — IDGenerator

- Implementa `IDGenerator` gerando **UUID v7** (D-008).

### 4.5 Driven adapter — Logger

- Implementa `Logger` emitindo JSON no formato OpenTelemetry (`Timestamp`,
  `SeverityText`, `Body`, `Attributes`) — D-006.

---

## 5. Fluxo de uma inferência

1. O adapter HTTP (Gin) recebe `POST /v1/inferences`, valida e faz binding do
   payload.
2. Gera o `inference id` (UUID v7) e loga o início do processamento.
3. Chama a porta driving `InferenceService.Infer(policyDOT, input)`.
4. O serviço aciona a porta `Parser` → obtém o `Graph` e valida a estrutura.
5. Percorre o grafo a partir de `start`, usando a porta `Evaluator` para decidir
   a primeira aresta verdadeira e aplicando o `Result` de cada nó visitado.
6. Retorna a `Inference` (input + output enriquecido).
7. O adapter serializa `output` ou mapeia o erro tipado para o status HTTP.

---

## 6. Diagramas

Todos os diagramas estão em Mermaid, coerente com os demais artefatos `.mmd` do
projeto.

### 6.1 Diagrama de Componentes (o hexágono)

Visão macro de ports & adapters: o núcleo no centro, os adapters ao redor e as
portas que os conectam. As setas seguem a regra de dependência (sempre para
dentro).

```mermaid
flowchart LR
    subgraph Driving["Driving adapters (inbound)"]
        HTTP["HTTP Adapter<br/>(Gin)<br/>POST /v1/inferences"]
    end

    subgraph Core["Núcleo (domínio + aplicação)"]
        direction TB
        SVC["InferenceService<br/>(caso de uso)"]
        DOM["Entidades de domínio<br/>Graph · Node · Edge · Facts · Inference"]
        SVC --- DOM
    end

    subgraph Driven["Driven adapters (outbound)"]
        PARSER["DOT Parser Adapter<br/>(gographviz)"]
        EVAL["Evaluator Adapter"]
        IDGEN["IDGenerator Adapter<br/>(UUID v7)"]
        LOG["Logger Adapter<br/>(OpenTelemetry JSON)"]
    end

    %% porta driving
    HTTP -->|"porta driving<br/>InferenceService"| SVC

    %% portas driven
    SVC -->|"porta Parser"| PARSER
    SVC -->|"porta Evaluator"| EVAL
    SVC -->|"porta IDGenerator"| IDGEN
    SVC -->|"porta Logger"| LOG
```

### 6.2 Diagrama de Classes

Estrutura estática: entidades de domínio, interfaces das portas e adapters que
as implementam.

```mermaid
classDiagram
    %% ---------- Domínio ----------
    class Graph {
        +map~string,Node~ Nodes
        +map~string,Edge[]~ Edges
    }
    class Node {
        +string Name
        +Facts Result
    }
    class Edge {
        +string To
        +string Cond
    }
    class Facts {
        <<map[string]any>>
        +Clone() Facts
        +Apply(result Facts)
    }
    class Inference {
        +string ID
        +Facts Input
        +Facts Output
    }

    Graph "1" o-- "*" Node
    Graph "1" o-- "*" Edge
    Node "1" *-- "1" Facts : Result
    Inference "1" *-- "2" Facts : Input/Output

    %% ---------- Portas (interfaces) ----------
    class InferenceService {
        <<interface>>
        +Infer(policyDOT string, input Facts) Inference
    }
    class Parser {
        <<interface>>
        +Parse(dot string) Graph
    }
    class Evaluator {
        <<interface>>
        +Eval(cond string, facts Facts) bool
    }
    class IDGenerator {
        <<interface>>
        +NewID() string
    }
    class Logger {
        <<interface>>
        +Info(body string, attrs map)
        +Error(body string, attrs map)
    }

    %% ---------- Aplicação ----------
    class Engine {
        -Parser parser
        -Evaluator evaluator
        -IDGenerator idgen
        -Logger logger
        +Infer(policyDOT string, input Facts) Inference
    }
    Engine ..|> InferenceService : implementa
    Engine ..> Parser : usa
    Engine ..> Evaluator : usa
    Engine ..> IDGenerator : usa
    Engine ..> Logger : usa
    Engine ..> Graph : produz/percorre
    Engine ..> Inference : produz

    %% ---------- Adapters ----------
    class HTTPHandler {
        +Handle(c *gin.Context)
    }
    class GographvizParser
    class ExprEvaluator
    class UUIDv7Generator
    class OTelLogger

    HTTPHandler ..> InferenceService : aciona (driving)
    GographvizParser ..|> Parser
    ExprEvaluator ..|> Evaluator
    UUIDv7Generator ..|> IDGenerator
    OTelLogger ..|> Logger
```

### 6.3 Diagrama de Sequência

Fluxo de uma requisição de inferência bem-sucedida, ponta a ponta.

```mermaid
sequenceDiagram
    autonumber
    actor Client as Cliente
    participant HTTP as HTTP Adapter (Gin)
    participant SVC as InferenceService (Engine)
    participant ID as IDGenerator
    participant LOG as Logger
    participant P as Parser
    participant E as Evaluator

    Client->>HTTP: POST /v1/inferences (policy_dot, input)
    HTTP->>HTTP: bind e validacao do payload
    HTTP->>ID: NewID()
    ID-->>HTTP: uuid v7
    HTTP->>LOG: Info inference started
    HTTP->>SVC: Infer(policyDOT, input)

    SVC->>P: Parse(policyDOT)
    P-->>SVC: Graph validado (start, sem ciclo, sem aresta pendente)

    SVC->>SVC: clona input em facts e inicia no no start
    loop enquanto houver aresta candidata
        SVC->>E: Eval(edge.Cond, facts)
        E-->>SVC: true / false
        Note over SVC: segue a PRIMEIRA aresta verdadeira e aplica o Result do no destino
    end

    SVC-->>HTTP: Inference (id, input, output)
    HTTP->>LOG: Info inference completed
    HTTP-->>Client: 200 OK (output)
```

> Caminho de erro (resumo): se `Parse` retornar erro tipado, o `InferenceService`
> o propaga e o HTTP Adapter mapeia para o status correspondente (D-003) —
> `400` para `ErrInvalidDOT`; `422` para `ErrNoStartNode`, `ErrInvalidCond`,
> `ErrDanglingEdge`, `ErrCycle`.
