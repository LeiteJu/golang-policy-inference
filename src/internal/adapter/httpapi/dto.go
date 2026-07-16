package httpapi

// DTOs da borda HTTP. Usam map[string]any (não domain.Facts) para manter o
// tipo de domínio fora do transporte e preservar exatamente o contrato de
// payload definido em docs/contracts.md.

// InferRequest é o corpo da requisição POST /v1/inferences.
type InferRequest struct {
	PolicyDOT string         `json:"policy_dot"`
	Input     map[string]any `json:"input"`
}

// InferResponse é o corpo de sucesso.
//
// InferenceID (UUID v7) fica como campo IRMÃO de Output, não dentro dele: o
// output contém apenas os fatos de negócio (input + inferidos), enquanto o id
// é metadado de rastreamento. Mantê-los separados evita colisão com variáveis
// da política e não polui o resultado da inferência.
type InferResponse struct {
	InferenceID string         `json:"inference_id"`
	Output      map[string]any `json:"output"`
}

// ErrorResponse é o corpo padronizado de erro (D-004).
type ErrorResponse struct {
	Error string `json:"error"`
}
