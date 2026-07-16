package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"policyinference/internal/domain"
	"policyinference/internal/ports"
)

// --- stubs ---

type stubService struct {
	inf domain.Inference
	err error
}

func (s stubService) Infer(string, domain.Facts) (domain.Inference, error) {
	return s.inf, s.err
}

type nopLogger struct{}

func (nopLogger) Info(string, map[string]any)  {}
func (nopLogger) Error(string, map[string]any) {}

func newTestServer(svc ports.InferenceService) http.Handler {
	gin.SetMode(gin.TestMode)
	return NewRouter(NewHandler(svc, nopLogger{}))
}

func do(t *testing.T, srv http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func TestHandlerSuccess(t *testing.T) {
	svc := stubService{inf: domain.Inference{
		ID:     "id-1",
		Output: domain.Facts{"age": 20.0, "approved": true},
	}}
	srv := newTestServer(svc)

	rec := do(t, srv, http.MethodPost, "/v1/inferences", `{"policy_dot":"digraph{}","input":{"age":20}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status esperado 200, veio %d (%s)", rec.Code, rec.Body.String())
	}

	var resp InferResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	if resp.InferenceID != "id-1" {
		t.Errorf("inference_id esperado id-1, veio %q", resp.InferenceID)
	}
	if resp.Output["approved"] != true {
		t.Errorf("output incorreto: %v", resp.Output)
	}
}

func TestHandlerMissingPolicyDOT(t *testing.T) {
	srv := newTestServer(stubService{})
	rec := do(t, srv, http.MethodPost, "/v1/inferences", `{"input":{"age":20}}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status esperado 400, veio %d", rec.Code)
	}
}

func TestHandlerInvalidJSON(t *testing.T) {
	srv := newTestServer(stubService{})
	rec := do(t, srv, http.MethodPost, "/v1/inferences", `{not json`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status esperado 400, veio %d", rec.Code)
	}
}

func TestHandlerErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"invalid dot", domain.ErrInvalidDOT, http.StatusBadRequest},
		{"no start", domain.ErrNoStartNode, http.StatusUnprocessableEntity},
		{"invalid cond", domain.ErrInvalidCond, http.StatusUnprocessableEntity},
		{"dangling", domain.ErrDanglingEdge, http.StatusUnprocessableEntity},
		{"cycle", domain.ErrCycle, http.StatusUnprocessableEntity},
		{"unexpected", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(stubService{err: tc.err})
			rec := do(t, srv, http.MethodPost, "/v1/inferences", `{"policy_dot":"digraph{}"}`)
			if rec.Code != tc.want {
				t.Fatalf("status esperado %d, veio %d", tc.want, rec.Code)
			}
			var resp ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Error == "" {
				t.Errorf("corpo de erro inválido: %s", rec.Body.String())
			}
		})
	}
}

func TestHandlerMethodNotAllowed(t *testing.T) {
	srv := newTestServer(stubService{})
	rec := do(t, srv, http.MethodGet, "/v1/inferences", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status esperado 405, veio %d", rec.Code)
	}
}
