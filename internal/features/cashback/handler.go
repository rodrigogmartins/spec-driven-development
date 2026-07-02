package cashback

import (
	"context"
	"fmt"
	"math"
)

// Parâmetros das regras de negócio. Ver specs/features/calculo-cashback.spec.md.
const (
	minPurchaseAmount  = 1.0   // RN-01: compras abaixo de R$ 1,00 não geram cashback
	monthlyCashbackCap = 100.0 // RN-05: teto mensal de cashback
)

// RN-02: percentual base por Categoria de compra.
var categoryRates = map[string]float64{
	"supermercado": 0.03,
	"combustivel":  0.02,
	"restaurante":  0.01,
	"farmacia":     0.01,
	"outros":       0.01,
}

// RN-03: multiplicador do Tier do cliente sobre o percentual base.
var tierMultipliers = map[string]float64{
	"standard": 1.0,
	"gold":     1.5,
	"black":    2.0,
}

// IsValidCategory informa se a categoria pertence ao enum suportado (RN-02).
func IsValidCategory(category string) bool {
	_, ok := categoryRates[category]
	return ok
}

// IsValidTier informa se o tier pertence ao enum suportado (RN-03).
func IsValidTier(tier string) bool {
	_, ok := tierMultipliers[tier]
	return ok
}

// Command é a entrada do cálculo de cashback (camada de negócio).
type Command struct {
	PurchaseAmount      float64
	Category            string
	Tier                string
	AccumulatedCashback float64
}

// Response é o resultado do cálculo de cashback.
type Response struct {
	CashbackAmount float64  `json:"cashbackAmount"`
	EffectiveRate  float64  `json:"effectiveRate"`
	Reasons        []string `json:"reasons"`
}

// Handler contém a lógica de negócio do cálculo de cashback.
type Handler struct{}

// NewHandler cria o handler de negócio.
func NewHandler() *Handler { return &Handler{} }

// Handle aplica as regras de negócio e devolve o cashback da compra.
// Pressupõe que Category e Tier já foram validados contra o enum (RN-02/RN-03).
func (h *Handler) Handle(_ context.Context, cmd Command) Response {
	// RN-01: compras abaixo de R$ 1,00 não geram cashback; encerra o cálculo.
	if cmd.PurchaseAmount < minPurchaseAmount {
		return Response{
			CashbackAmount: 0,
			EffectiveRate:  0,
			Reasons:        []string{"compra abaixo de R$ 1,00 não gera cashback"},
		}
	}

	// RN-02: percentual base pela categoria.
	baseRate := categoryRates[cmd.Category]
	// RN-03: multiplicador do tier → percentual efetivo.
	multiplier := tierMultipliers[cmd.Tier]
	effectiveRate := baseRate * multiplier

	// RN-04: cashback = valor × percentual efetivo, arredondado a 2 casas (half-up).
	calculated := roundHalfUp(cmd.PurchaseAmount * effectiveRate)

	reasons := make([]string, 0, 2)
	reasons = append(reasons, fmt.Sprintf("%s %s × %s %s = %s (R$ %.2f)",
		cmd.Category, formatPercent(baseRate), cmd.Tier, formatMultiplier(multiplier),
		formatPercent(effectiveRate), calculated))

	// RN-05: concede min(calculado, teto − acumulado); acumulado mensal nunca excede R$ 100,00.
	remaining := roundHalfUp(monthlyCashbackCap - cmd.AccumulatedCashback)
	if remaining < 0 {
		remaining = 0
	}
	granted := calculated
	if granted > remaining {
		granted = remaining
		reasons = append(reasons, fmt.Sprintf("limitado ao teto mensal de R$ %.2f (restavam R$ %.2f)", monthlyCashbackCap, remaining))
	}

	return Response{
		CashbackAmount: granted,
		EffectiveRate:  effectiveRate,
		Reasons:        reasons,
	}
}

// roundHalfUp arredonda um valor monetário a 2 casas decimais com half-up (RN-04).
// math.Round arredonda "metade para longe do zero"; para valores não-negativos isso é half-up.
func roundHalfUp(v float64) float64 {
	return math.Round(v*100) / 100
}

func formatPercent(rate float64) string {
	return fmt.Sprintf("%g%%", rate*100)
}

func formatMultiplier(m float64) string {
	return fmt.Sprintf("%gx", m)
}
