// Package httpapi é o adapter DRIVING de entrada: expõe a inferência via HTTP
// usando Gin. Faz binding do payload, aciona a porta ports.InferenceService e
// traduz erros de domínio para status HTTP (D-003).
package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"policyinference/internal/domain"
	"policyinference/internal/ports"
)

// Handler acopla o caso de uso e o logger à borda HTTP.
type Handler struct {
	service ports.InferenceService
	logger  ports.Logger
}

// NewHandler injeta as dependências do handler.
func NewHandler(service ports.InferenceService, logger ports.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// Infer trata POST /v1/inferences.
func (h *Handler) Infer(c *gin.Context) {
	var req InferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", map[string]any{"code.filepath": "handler.go", "error": err.Error()})
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "corpo da requisição inválido"})
		return
	}

	// Validação manual de campo obrigatório: sem framework de binding tags.
	if req.PolicyDOT == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "policy_dot é obrigatório"})
		return
	}

	inf, err := h.service.Infer(req.PolicyDOT, domain.Facts(req.Input))
	if err != nil {
		status := statusFor(err)
		h.logger.Error("inference failed", map[string]any{
			"code.filepath": "handler.go",
			"status":        status,
			"error":         err.Error(),
		})
		c.JSON(status, ErrorResponse{Error: err.Error()})
		return
	}

	h.logger.Info("inference completed", map[string]any{
		"code.filepath": "handler.go",
		"inference_id":  inf.ID,
	})
	c.JSON(http.StatusOK, InferResponse{
		InferenceID: inf.ID,
		Output:      map[string]any(inf.Output),
	})
}

// statusFor mapeia um erro de domínio para o status HTTP correspondente.
//
//	ErrInvalidDOT                                              -> 400
//	ErrNoStartNode, ErrInvalidCond, ErrDanglingEdge, ErrCycle  -> 422
//	qualquer outro                                             -> 500
func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrInvalidDOT):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrNoStartNode),
		errors.Is(err, domain.ErrInvalidCond),
		errors.Is(err, domain.ErrDanglingEdge),
		errors.Is(err, domain.ErrCycle):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
