// Command server é o ponto de entrada do serviço de inferência de políticas.
//
// Faz a injeção manual das dependências (composição da arquitetura hexagonal)
// e sobe o servidor HTTP. Não há framework de DI: o tamanho do problema não
// justifica.
package main

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"policyinference/internal/adapter/dotparser"
	"policyinference/internal/adapter/eval"
	"policyinference/internal/adapter/httpapi"
	"policyinference/internal/adapter/idgen"
	"policyinference/internal/services"
	"policyinference/pkg/otellog"
)

// defaultPort é a porta padrão do serviço (D-015). Configurável via env PORT.
const defaultPort = "8080"

func main() {
	logger := otellog.New(os.Stdout)

	// Composição: serviço de aplicação com as portas driven injetadas.
	engine := services.NewEngine(
		dotparser.New(),
		eval.New(),
		idgen.New(),
	)

	// Adapter de entrada.
	handler := httpapi.NewHandler(engine, logger)

	gin.SetMode(gin.ReleaseMode)
	router := httpapi.NewRouter(handler)

	addr := ":" + port()
	logger.Info("server starting", map[string]any{
		"code.filepath": "main.go",
		"addr":          addr,
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", map[string]any{
			"code.filepath": "main.go",
			"error":         err.Error(),
		})
		os.Exit(1)
	}
}

// port resolve a porta de escuta: env PORT quando definida, senão defaultPort.
func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return defaultPort
}
