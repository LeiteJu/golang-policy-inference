# Registro de Decisões

Este documento registra as decisões tomadas ao consolidar o **contrato de API**
(`docs/contracts.md`) que **divergem** do enunciado (`README.md`) ou que o
**aprimoram**. Nem toda decisão aqui é arquitetural — várias são de design de
contrato, nomenclatura e tratamento de erro.

Para cada decisão: o que o enunciado diz, o que foi decidido, e o porquê.

---

## D-001 — Endpoint versionado

**Tipo:** Aprimoramento

### Enunciado

O README define o endpoint literalmente como `POST /infer`, sem versão.

### Decisão

Adotar o prefixo de versão: `POST /v1/...`.

### Porquê

Versionar a API por path permite evoluir o contrato no futuro (novos campos com
semântica incompatível, mudança de formato) sem quebrar clientes que já
consomem a versão atual. É um sinal barato de maturidade de design e não custa
nada agora.

---

## D-002 — Nome do recurso no plural (`inferences`)

**Tipo:** Aprimoramento

### Enunciado

`POST /infer` — o path usa o **verbo** `infer`.

### Decisão

Usar o recurso no plural: `POST /v1/inferences`.

### Porquê

Em REST, a URI deve nomear um **recurso** (substantivo), não uma ação — o verbo
já é expresso pelo método HTTP. `POST /v1/inferences` lê-se como "crie uma nova
inferência nesta coleção", que descreve exatamente a operação: cada requisição
produz uma inferência nova e independente. Boa prática consolidada de URI naming.

---

## D-003 — Taxonomia de status HTTP (400 vs 422)

**Tipo:** Aprimoramento

### Decisão

Separar as classes de falha por status, com base nos erros de domínio:

| Status | Quando |
|--------|--------|
| `400 Bad Request` | Entrada não interpretável: JSON inválido, `policy_dot` ausente, DOT malformado (`ErrInvalidDOT`). |
| `422 Unprocessable Entity` | DOT interpretado, mas política semanticamente inválida: `ErrNoStartNode`, `ErrInvalidCond`, `ErrDanglingEdge`, `ErrCycle`. |
| `405 Method Not Allowed` | Método diferente de `POST` no path do recurso. |
| `500 Internal Server Error` | Falha inesperada. |

### Porquê

A distinção `400` × `422` separa "não consegui entender o que você mandou" de
"entendi, mas o conteúdo viola as regras de negócio". Isso ajuda o consumidor a
saber se o problema está no **formato** do payload ou na **lógica** da política,
sem precisar interpretar a mensagem de erro. `405` é erro de protocolo tratado
na camada de roteamento, antes de a política ser processada — por isso fica fora
da tabela de erros de domínio.

---

## D-004 — Corpo de erro padronizado

**Tipo:** Aprimoramento

### Decisão

Respostas de erro retornam um JSON com o campo `error` (string legível):

```json
{ "error": "policy_dot is required" }
```

### Porquê

Um shape de erro previsível e consistente permite que o cliente trate falhas de
forma programática, sem depender de parsear texto solto ou do corpo variar entre
os tipos de erro.

---

## D-005 — Semântica de precedência no `output`

**Tipo:** Esclarecimento / Aprimoramento

### Enunciado

O README diz que o `output` deve conter "variáveis de entrada + variáveis
inferidas", mas não define o comportamento quando uma variável inferida tem o
**mesmo nome** de uma variável de entrada.

### Decisão

Em caso de conflito de chave, o valor **atribuído durante a inferência
sobrescreve** o valor de entrada.

### Porquê

É o comportamento coerente com a ideia de "enriquecer": a política existe
justamente para derivar/atualizar fatos. Se o input pudesse prevalecer sobre a
inferência, o resultado da política poderia ser silenciosamente ignorado.
Deixar isso explícito no contrato evita interpretações divergentes na
implementação e nos testes.

---

## D-006 — Formato de log estruturado (OpenTelemetry)

**Tipo:** Aprimoramento

### Enunciado

O README pede apenas "logging básico", sem definir formato, campos ou estrutura.

### Decisão

Emitir logs **estruturados em JSON**, seguindo o padrão de campos do
**OpenTelemetry Logs Data Model**. Cada linha de log contém, no mínimo:

| Campo | Significado |
|-------|-------------|
| `Timestamp` | Momento em que o evento ocorreu. |
| `SeverityText` | Nível textual do log (ex.: `INFO`, `WARN`, `ERROR`). |
| `Body` | Mensagem do evento. |
| `Attributes` | Metadados do evento — inclui a origem do log (arquivo/componente que o emitiu). |

Exemplo de uma linha de log:

```json
{
  "Timestamp": "2026-07-14T12:00:00Z",
  "SeverityText": "INFO",
  "Body": "inference completed",
  "Attributes": {
    "code.filepath": "handler.go"
  }
}
```

### Porquê

Adotar o vocabulário do OpenTelemetry desde o início mantém os logs
interoperáveis com coletores e backends de observabilidade (OTel Collector,
Loki, etc.) sem retrabalho de mapeamento. O formato JSON torna os logs
parseáveis por máquina, e o atributo de origem (`code.filepath`) apontando para
o arquivo emissor facilita rastrear a origem de cada evento durante a depuração — especialmente
sob carga (o serviço deve suportar 50 RPS). É um passo pequeno além do "logging
básico" pedido, mas alinha o serviço a um padrão de mercado consolidado.

---

## D-007 — Versão do Go

**Tipo:** Aprimoramento

### Enunciado

O README pede uma aplicação em Go ("código idiomático Go"), mas não especifica a
versão da linguagem.

### Decisão

Fixar a versão **Go 1.26.5** como alvo do projeto (declarada no `go.mod` e usada
no build/CI).

### Porquê

Definir uma versão explícita torna o build reprodutível e evita divergências de
comportamento entre ambientes de desenvolvimento, avaliação e execução. Fixar
uma versão recente e estável dá acesso aos recursos mais atuais da linguagem e
da biblioteca padrão (por exemplo, o roteamento por método no `http.ServeMux`),
mantendo o serviço alinhado a uma base suportada.

---

## D-008 — Identificador de inferência (UUID v7)

**Tipo:** Aprimoramento

### Enunciado

O README não menciona identificação/rastreamento das inferências executadas.

### Decisão

Gerar um **inference id** no formato **UUID v7** para cada inferência
processada.

### Porquê

O UUID v7 é ordenável por tempo (os bits mais significativos derivam de um
timestamp), o que combina unicidade global com ordenação cronológica natural —
útil para correlacionar logs e ordenar eventos sem um campo de tempo separado.
Comparado ao v4 (puramente aleatório), o v7 preserva localidade temporal, o que
é vantajoso caso os ids venham a ser indexados ou persistidos no futuro.

---

## D-009 — Empacotamento com Docker (multistage + Alpine)

**Tipo:** Aprimoramento

### Enunciado

O README permite serviço HTTP containerizado como forma de entrega, mas não
detalha o empacotamento.

### Decisão

Encapsular a solução em uma imagem **Docker** com **multistage build**:

- **Stage de build:** compila o binário Go.
- **Stage final:** imagem baseada em **Alpine**, contendo apenas o binário.

### Porquê

O multistage build separa o ambiente de compilação (toolchain Go, dependências)
do artefato final, resultando numa imagem pequena que carrega apenas o
necessário para executar. A base Alpine é enxuta, o que reduz o tamanho da
imagem e a superfície de ataque. Como o binário Go é autocontido, não é preciso
levar o toolchain para a imagem de runtime.

---

## D-010 — Sem autenticação nem autorização

**Tipo:** Simplificação (escopo)

### Enunciado

O README não menciona requisitos de segurança de acesso.

### Decisão

A API **não** terá autenticação nem autorização, por simplicidade e por estar
fora do escopo do case.

### Porquê

O foco do desafio é a inferência de políticas, performance e qualidade de
código. Adicionar uma camada de auth exigiria decisões (esquema, emissão de
credenciais, gestão de segredos) que não agregam ao que está sendo avaliado.

> Atenção: um endpoint HTTP sem autenticação fica aberto a qualquer chamador com
> acesso à rede. Isso é aceitável para um case técnico, mas **não** deve ir para
> um ambiente produtivo exposto sem antes adicionar controle de acesso
> (API gateway, token, mTLS ou equivalente).

---

## D-011 — Arquitetura hexagonal (ports & adapters)

**Tipo:** Aprimoramento

### Enunciado

O README não prescreve organização arquitetural.

### Decisão

Estruturar o serviço em **arquitetura hexagonal** (ports & adapters): um núcleo
de domínio (inferência de políticas) independente de infraestrutura, cercado por
adapters que implementam as portas (entrada HTTP, parser DOT, avaliador de
condições).

### Porquê

O núcleo de inferência é uma função pura `(policy_dot, input) → output`, sem I/O
nem estado externo. Isolá-lo atrás de portas mantém a lógica de negócio
testável e "benchmarkável" sem depender de detalhes de transporte ou de
bibliotecas específicas (framework HTTP, biblioteca de parse). Também facilita
trocar implementações de adapter (por exemplo, o avaliador de condições) sem
tocar no domínio.

---

## D-012 — Framework HTTP: Gin

**Tipo:** Aprimoramento

### Enunciado

O README pede um endpoint HTTP `POST`, sem indicar como expô-lo.

### Decisão

Usar o **Gin** como framework HTTP para expor o endpoint, na camada de adapter
de entrada da arquitetura hexagonal (D-011).

### Porquê

O Gin oferece roteamento, binding/validação de payload e middleware de forma
concisa, reduzindo o código repetitivo de tratamento de requisição/resposta.
Como o serviço adota arquitetura hexagonal, o Gin fica confinado ao adapter de
entrada — o domínio permanece agnóstico ao framework, preservando a
testabilidade do núcleo.

---

## D-013 — Cobertura mínima de testes unitários (90%)

**Tipo:** Aprimoramento

### Enunciado

O README pede "testes unitários", mas não define uma meta de cobertura.

### Decisão

Estabelecer uma **cobertura mínima de 90%** para os testes unitários, verificada
no build/CI (ex.: `go test -cover`), tratando a queda abaixo do limite como
falha.

### Porquê

Uma meta explícita transforma "tem testes" em um critério objetivo e
verificável. 90% é um alvo alto o suficiente para exercitar os caminhos
relevantes do núcleo de inferência (travessia, avaliação de condições, erros
tipados) sem cair na perseguição dos 100%, que costuma custar caro para cobrir
ramos triviais ou de baixo valor. O núcleo, por ser uma função pura sem I/O
(D-011), é naturalmente fácil de cobrir, o que torna a meta realista.

---

## D-014 — Avaliação de condições apenas em arestas visitadas

**Tipo:** Esclarecimento / Convenção

### Enunciado

O README descreve "avaliar as arestas de saída" e "seguir a primeira condição
verdadeira", mas não deixa explícito o escopo da avaliação — em especial, o que
acontece com arestas de nós que nunca são alcançados.

### Decisão

Adotar a convenção de que **apenas arestas efetivamente visitadas durante a
travessia têm sua `cond` avaliada**. A avaliação é **preguiçosa (lazy)** e segue
a ordem das arestas de saída do nó corrente: para na **primeira** condição
verdadeira, sem avaliar as arestas restantes daquele nó nem as de nós não
alcançados.

### Porquê

A execução é determinística e percorre um único caminho (README). Avaliar
condições de arestas que não fazem parte do caminho seria trabalho desperdiçado
e poderia mascarar problemas: uma `cond` inválida em um ramo nunca percorrido
**não** deve, em tempo de execução, quebrar uma inferência que sequer passa por
ali. Isso mantém o custo por requisição proporcional ao caminho seguido
(favorável ao alvo de P90 < 30ms) e torna o comportamento previsível.

> Nota: isso se refere à avaliação **em runtime** das expressões. A validação
> **estrutural** eager do grafo (existência de `start`, ausência de ciclo,
> arestas sem destino pendente — `ErrDanglingEdge`, `ErrCycle`) continua sendo
> feita logo após o parse, independentemente do caminho. Validação de sintaxe de
> `cond` que dependa de contexto de runtime só ocorre quando a aresta é avaliada.

---

## D-015 — Porta de exposição do serviço (8080)

**Tipo:** Convenção

### Enunciado

O README exige um endpoint HTTP `POST`, mas não define em que porta o serviço
escuta.

### Decisão

Expor o serviço HTTP na porta **8080**. O valor é o padrão, mas fica
**configurável** por variável de ambiente (`PORT`), com `8080` como fallback.

### Porquê

`8080` é a porta convencional para serviços HTTP em ambiente de desenvolvimento
e dentro de containers — não exige privilégios de root (ao contrário da 80),
evita conflito com servidores já ocupando a 80/443 na máquina do avaliador e é a
porta que a maioria das ferramentas e exemplos assume por padrão. Mantê-la
configurável via `PORT` preserva a flexibilidade para orquestradores
(Docker/Kubernetes) que injetam a porta em runtime, sem acoplar o valor ao
código. O `Dockerfile` declara `EXPOSE 8080` de forma coerente com esse padrão.

---

## D-016 — Exposição do `inference_id` na resposta

**Tipo:** Aprimoramento

### Enunciado

O enunciado define a resposta apenas como `{"output": {...}}`. O `inference_id`
(D-008) era gerado e registrado em log, mas nunca retornado ao cliente.

### Decisão

Retornar o `inference_id` no corpo da resposta como **campo irmão** de `output`:

```json
{ "inference_id": "<uuid v7>", "output": { ... } }
```

### Porquê

Sem devolver o id ao cliente, a correlação ponta a ponta fica capenga: o cliente
não tem como referenciar a execução ao abrir um chamado ou cruzar com os logs do
serviço. Expor o id fecha esse laço.

A escolha de deixá-lo **fora** de `output` é deliberada: `output` representa os
fatos de negócio (entrada + inferidos), enquanto o `inference_id` é metadado de
rastreamento. Misturá-los (colocar o id dentro de `output`) violaria a separação
entre resultado de negócio e metadado, além de arriscar colisão com uma variável
de política de mesmo nome. Um campo irmão mantém as duas preocupações separadas
e o contrato autoexplicativo.

Alternativa considerada: expor via header `X-Inference-Id`. É idiomático para
IDs de correlação e não altera o corpo, mas exige que o cliente leia headers —
menos conveniente para quem consome apenas o JSON. Como o valor é útil no próprio
payload de resposta, optou-se pelo campo no corpo. (Nada impede adicionar o
header também no futuro.)
