# Contratos de API

Este documento descreve o contrato HTTP do serviço de inferência de políticas
declarativas (DAGs descritas em Graphviz DOT).

---

## POST /v1/inferences

Executa a inferência de uma política sobre um conjunto de variáveis de entrada e
retorna as variáveis enriquecidas.

### Requisição

- **Método:** `POST`
- **Path:** `/v1/inferences`
- **Content-Type:** `application/json`

#### Corpo (request body)

| Campo        | Tipo     | Obrigatório | Descrição                                                        |
|--------------|----------|-------------|------------------------------------------------------------------|
| `policy_dot` | `string` | Sim         | Política declarativa no formato Graphviz DOT (`digraph { ... }`). |
| `input`      | `object` | Sim         | Mapa de variáveis de entrada. Valores podem ser `string`, `number` ou `boolean`. |

##### Exemplo

```json
{
  "policy_dot": "digraph { start [result=\"\"]; ok [result=\"approved=true\"]; no [result=\"approved=false\"]; start -> ok [cond=\"age>=18\"]; start -> no [cond=\"age<18\"]; }",
  "input": {
    "age": 20
  }
}
```

### Resposta

- **Status:** `200 OK`
- **Content-Type:** `application/json`

#### Corpo (response body)

| Campo          | Tipo     | Descrição                                                                 |
|----------------|----------|---------------------------------------------------------------------------|
| `inference_id` | `string` | Identificador único da execução (UUID v7 — ver D-008), para rastreamento e correlação com logs. |
| `output`       | `object` | Variáveis de entrada mescladas com as variáveis inferidas pela política. |

O `inference_id` é **metadado de rastreamento** e fica fora de `output`, que
contém apenas os fatos de negócio (entrada + inferidos).

O `output` **sempre** contém:

- Todas as variáveis de entrada (`input`) originais.
- As variáveis atribuídas pelos nós visitados durante a inferência (`result`).

Em caso de conflito de chave, o valor atribuído durante a inferência sobrescreve
o valor de entrada.

##### Exemplo

```json
{
  "inference_id": "018f9c3a-1b2c-7def-8a1b-2c3d4e5f6a7b",
  "output": {
    "age": 20,
    "approved": true
  }
}
```

##### Exemplo completo (com segmentação)

Requisição:

```json
{
  "policy_dot": "digraph Policy { start [result=\"\"]; approved [result=\"approved=true,segment=prime\"]; rejected [result=\"approved=false\"]; review [result=\"approved=false,segment=manual\"]; start -> approved [cond=\"age>=18 && score>700\"]; start -> review [cond=\"age>=18 && score<=700\"]; start -> rejected [cond=\"age<18\"]; }",
  "input": {
    "age": 25,
    "score": 720
  }
}
```

Resposta:

```json
{
  "inference_id": "018f9c3a-1b2c-7def-8a1b-2c3d4e5f6a7b",
  "output": {
    "age": 25,
    "score": 720,
    "approved": true,
    "segment": "prime"
  }
}
```

---

## Modelo DOT (semântica do contrato)

A política é um grafo direcionado (DAG) descrito em DOT.

### Nós

- Representam **atribuições de variáveis** (resultados).
- O nó chamado **`start`** é sempre o ponto de entrada da inferência.

| Atributo | Significado                                   |
|----------|-----------------------------------------------|
| `result` | Atribuições aplicadas ao visitar o nó.        |

Formato do `result`:

```
key=value,key2=value2
```

Exemplo: `approved=true,segment=prime`

Um `result` vazio (`result=""`) não aplica atribuições (típico do nó `start`).

### Arestas

- Representam **condições lógicas** que controlam o caminho percorrido.

| Atributo | Significado                 |
|----------|-----------------------------|
| `cond`   | Expressão booleana avaliada. |

#### Operadores suportados

- Comparação: `==` `!=` `>` `<` `>=` `<=`
- Lógicos: `&&` `||`

#### Tipos suportados nas expressões

- `string`
- `number`
- `boolean`

> Não há suporte a operadores aritméticos.

### Regras de execução

1. Iniciar no nó `start`.
2. Avaliar as arestas de saída do nó atual.
3. Seguir a **primeira** condição verdadeira (execução determinística).
4. Aplicar o `result` do nó visitado às variáveis.
5. Repetir até:
   - não existir nova aresta válida, ou
   - atingir um nó folha.

---

## Tratamento de erros

Respostas de erro utilizam status HTTP apropriado e corpo JSON descritivo.

O mapeamento entre os erros de domínio e os status HTTP é o seguinte:

| Erro                | Status | Situação                                                        |
|---------------------|--------|-----------------------------------------------------------------|
| `ErrInvalidDOT`     | `400 Bad Request`          | Política `policy_dot` malformada / DOT inválido.    |
| `ErrNoStartNode`    | `422 Unprocessable Entity` | Política sem o nó de entrada `start`.               |
| `ErrInvalidCond`    | `422 Unprocessable Entity` | Expressão `cond` com sintaxe inválida.              |
| `ErrDanglingEdge`   | `422 Unprocessable Entity` | Aresta que aponta para um nó inexistente.           |
| `ErrCycle`          | `422 Unprocessable Entity` | Ciclo detectado (a política deve ser um DAG).       |

Regra geral:

- **`400 Bad Request`**: a entrada não pôde ser interpretada (JSON inválido,
  `policy_dot` ausente, ou DOT malformado — `ErrInvalidDOT`).
- **`405 Method Not Allowed`**: método diferente de `POST` no path `/v1/inferences`.
- **`422 Unprocessable Entity`**: o DOT foi interpretado, mas a política é
  semanticamente inválida (`ErrNoStartNode`, `ErrInvalidCond`, `ErrDanglingEdge`,
  `ErrCycle`).
- **`500 Internal Server Error`**: falha inesperada durante o processamento.

#### Corpo de erro (sugerido)

| Campo     | Tipo     | Descrição                          |
|-----------|----------|------------------------------------|
| `error`   | `string` | Mensagem legível descrevendo a falha. |

##### Exemplo

```json
{
  "error": "policy_dot is required"
}
```

> Observação: o mapeamento acima reflete os erros de domínio definidos no
> serviço. Note que apenas o DOT malformado retorna `400`; falhas de validação
> semântica da política (start ausente, condição inválida, aresta pendente e
> ciclo) retornam `422`.
