package credit_analysis

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// request é o contrato HTTP de entrada da análise.
type request struct {
	Age               int     `json:"age"`
	MonthlyIncome     float64 `json:"monthlyIncome"`
	CreditScore       int     `json:"creditScore"`
	MonthlyDebts      float64 `json:"monthlyDebts"`
	HasNegativeRecord bool    `json:"hasNegativeRecord"`
	RequestedLimit    float64 `json:"requestedLimit"`
	LoyaltyMonths     int     `json:"loyaltyMonths"`
}

// HTTPHandler adapta o Handler de negócio para HTTP (Gin).
type HTTPHandler struct {
	handler *Handler
}

// NewHTTPHandler cria o adaptador HTTP.
func NewHTTPHandler(handler *Handler) *HTTPHandler {
	return &HTTPHandler{handler: handler}
}

// RegisterRoutes registra as rotas do módulo.
func (h *HTTPHandler) RegisterRoutes(r gin.IRouter) {
	r.POST("/api/v1/credit-analysis", h.Handle)
}

// Handle recebe a requisição, valida o contrato e delega para a camada de negócio.
func (h *HTTPHandler) Handle(c *gin.Context) {
	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "corpo da requisição inválido")
		return
	}

	// Validação de contrato (erro de domínio INVALID_REQUEST). As recusas de negócio
	// (UNDERAGE etc.) são tratadas na camada de negócio e retornam 200/DENIED.
	if req.MonthlyIncome <= 0 {
		h.badRequest(c, "monthlyIncome deve ser maior que zero")
		return
	}

	resp := h.handler.Handle(c.Request.Context(), Command{
		Age:               req.Age,
		MonthlyIncome:     req.MonthlyIncome,
		CreditScore:       req.CreditScore,
		MonthlyDebts:      req.MonthlyDebts,
		HasNegativeRecord: req.HasNegativeRecord,
		RequestedLimit:    req.RequestedLimit,
		LoyaltyMonths:     req.LoyaltyMonths,
	})

	c.JSON(http.StatusOK, resp)
}

func (h *HTTPHandler) badRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": gin.H{"code": "INVALID_REQUEST", "message": message},
	})
}
