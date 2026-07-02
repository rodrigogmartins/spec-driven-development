package cashback

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestServer() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewHTTPHandler(NewHandler()).RegisterRoutes(r)
	return r
}

func post(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cashback", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Erros de contrato retornam 400 INVALID_REQUEST (tabela de erros da spec).
func TestHandleHTTP_InvalidRequest(t *testing.T) {
	r := newTestServer()

	cases := []struct {
		name string
		body string
	}{
		{"CAU-09: tier fora do enum", `{"purchaseAmount":100,"category":"supermercado","tier":"platinum"}`},
		{"CAU-10: categoria fora do enum", `{"purchaseAmount":100,"category":"joalheria","tier":"black"}`},
		{"CAU-11: purchaseAmount <= 0", `{"purchaseAmount":0,"category":"supermercado","tier":"black"}`},
		{"accumulatedCashback negativo", `{"purchaseAmount":100,"category":"outros","tier":"standard","accumulatedCashback":-1}`},
		{"body malformado", `{`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := post(t, r, tc.body)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("esperava 400, obteve %d (body=%s)", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "INVALID_REQUEST") {
				t.Fatalf("esperava código INVALID_REQUEST, obteve %s", w.Body.String())
			}
		})
	}
}

// Caminho feliz: compra elegível retorna 200 com o cashback calculado (CAU-01).
func TestHandleHTTP_Success(t *testing.T) {
	r := newTestServer()
	w := post(t, r, `{"purchaseAmount":100,"category":"supermercado","tier":"black"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"cashbackAmount":6`) {
		t.Fatalf("esperava cashbackAmount 6, obteve %s", w.Body.String())
	}
}
