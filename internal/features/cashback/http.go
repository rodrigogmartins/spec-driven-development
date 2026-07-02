package cashback

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// request é o contrato HTTP de entrada do cálculo de cashback.
type request struct {
	PurchaseAmount      float64 `json:"purchaseAmount"`
	Category            string  `json:"category"`
	Tier                string  `json:"tier"`
	AccumulatedCashback float64 `json:"accumulatedCashback"`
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
	r.POST("/api/v1/cashback", h.Handle)
}

// Handle recebe a requisição, valida o contrato e delega para a camada de negócio.
func (h *HTTPHandler) Handle(c *gin.Context) {
	var req request
	if err := c.ShouldBindJSON(&req); err != nil {
		h.badRequest(c, "corpo da requisição inválido")
		return
	}

	// Validação de contrato (erro de domínio INVALID_REQUEST). O resultado de negócio
	// (cashback 0 por valor abaixo do mínimo ou teto atingido) é tratado na camada de
	// negócio e retorna 200.
	if req.PurchaseAmount <= 0 {
		h.badRequest(c, "purchaseAmount deve ser maior que zero")
		return
	}
	if req.AccumulatedCashback < 0 {
		h.badRequest(c, "accumulatedCashback não pode ser negativo")
		return
	}
	if !IsValidCategory(req.Category) {
		h.badRequest(c, "category inválida: use supermercado, combustivel, restaurante, farmacia ou outros")
		return
	}
	if !IsValidTier(req.Tier) {
		h.badRequest(c, "tier inválido: use standard, gold ou black")
		return
	}

	resp := h.handler.Handle(c.Request.Context(), Command{
		PurchaseAmount:      req.PurchaseAmount,
		Category:            req.Category,
		Tier:                req.Tier,
		AccumulatedCashback: req.AccumulatedCashback,
	})

	c.JSON(http.StatusOK, resp)
}

func (h *HTTPHandler) badRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": gin.H{"code": "INVALID_REQUEST", "message": message},
	})
}
