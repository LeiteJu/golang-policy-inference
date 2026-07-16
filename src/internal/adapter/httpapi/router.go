package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter monta o roteador Gin com a rota de inferência e o tratamento de
// método não permitido (405 — D-003).
func NewRouter(h *Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// Habilita 405 em vez de 404 quando o path existe mas o método difere.
	r.HandleMethodNotAllowed = true
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, ErrorResponse{Error: "método não permitido"})
	})

	r.POST("/v1/inferences", h.Infer)

	return r
}
