package fraud_screening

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
	req := httptest.NewRequest(http.MethodPost, "/api/v1/fraud-screening", strings.NewReader(body))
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
		{"CAU-10: amount <= 0", `{"amount":0,"transactionCountry":"BR","customerCountry":"BR"}`},
		{"CAU-11: customerCountry vazio", `{"amount":100,"transactionCountry":"BR","customerCountry":""}`},
		{"transactionsLastHour negativo", `{"amount":100,"transactionCountry":"BR","customerCountry":"BR","transactionsLastHour":-1}`},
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

// Caminho feliz: transação sem sinais retorna 200 APPROVED (CAU-08).
func TestHandleHTTP_Approved(t *testing.T) {
	r := newTestServer()
	w := post(t, r, `{"amount":500,"transactionCountry":"BR","customerCountry":"BR","transactionsLastHour":1}`)
	if w.Code != http.StatusOK {
		t.Fatalf("esperava 200, obteve %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"decision":"APPROVED"`) {
		t.Fatalf("esperava decision APPROVED, obteve %s", w.Body.String())
	}
}
