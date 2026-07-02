package fraud_screening

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// request é o contrato HTTP de entrada da triagem.
type request struct {
	Amount               float64 `json:"amount"`
	TransactionCountry   string  `json:"transactionCountry"`
	CustomerCountry      string  `json:"customerCountry"`
	TransactionsLastHour int     `json:"transactionsLastHour"`
	CardBlocked          bool    `json:"cardBlocked"`
	MerchantBlacklisted  bool    `json:"merchantBlacklisted"`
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
	r.POST("/api/v1/fraud-screening", h.Handle)
}

// Handle recebe a requisição, valida o contrato e delega para a camada de negócio.
func (h *HTTPHandler) Handle(c *gin.Context) {
	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "corpo da requisição inválido")
		return
	}

	// Validação de contrato (erro de domínio INVALID_REQUEST). As decisões de negócio
	// (APPROVED/REVIEW/DENIED) são tratadas na camada de negócio e retornam 200.
	if req.Amount <= 0 {
		h.badRequest(c, "amount deve ser maior que zero")
		return
	}
	if req.TransactionCountry == "" || req.CustomerCountry == "" {
		h.badRequest(c, "transactionCountry e customerCountry são obrigatórios")
		return
	}
	if req.TransactionsLastHour < 0 {
		h.badRequest(c, "transactionsLastHour não pode ser negativo")
		return
	}

	resp := h.handler.Handle(c.Request.Context(), Command{
		Amount:               req.Amount,
		TransactionCountry:   req.TransactionCountry,
		CustomerCountry:      req.CustomerCountry,
		TransactionsLastHour: req.TransactionsLastHour,
		CardBlocked:          req.CardBlocked,
		MerchantBlacklisted:  req.MerchantBlacklisted,
	})

	c.JSON(http.StatusOK, resp)
}

func (h *HTTPHandler) badRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": gin.H{"code": "INVALID_REQUEST", "message": message},
	})
}
