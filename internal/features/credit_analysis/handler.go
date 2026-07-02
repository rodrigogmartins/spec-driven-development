package credit_analysis

import (
	"context"
	"fmt"
	"math"
)

// Decision é o resultado de uma análise de crédito.
type Decision string

const (
	DecisionApproved Decision = "APPROVED"
	DecisionDenied   Decision = "DENIED"
)

// Parâmetros das regras de negócio. Ver specs/features/analise-credito.spec.md.
const (
	minAge           = 18      // RN-01
	minMonthlyIncome = 1000.0  // RN-02
	minCreditScore   = 500     // RN-04
	maxCommitment    = 0.5     // RN-05
	maxApprovedLimit = 50000.0 // RN-08

	loyaltyBonusMinMonths = 12   // RN-09
	loyaltyBonusRate      = 0.20 // RN-09
)

// Command é a entrada da análise (camada de negócio).
type Command struct {
	Age               int
	MonthlyIncome     float64
	CreditScore       int
	MonthlyDebts      float64
	HasNegativeRecord bool
	RequestedLimit    float64
	LoyaltyMonths     int
}

// Response é o resultado da análise.
type Response struct {
	Decision      Decision `json:"decision"`
	ApprovedLimit float64  `json:"approvedLimit"`
	Reasons       []string `json:"reasons"`
}

// Handler contém a lógica de negócio da análise de crédito.
type Handler struct{}

// NewHandler cria o handler de negócio.
func NewHandler() *Handler { return &Handler{} }

// Handle aplica as regras de negócio e devolve a decisão.
func (h *Handler) Handle(_ context.Context, cmd Command) Response {
	// Portões de recusa (RN-01..RN-05): avaliados na ordem, todos os motivos são coletados.
	var denials []string

	// RN-01: idade mínima de 18 anos.
	if cmd.Age < minAge {
		denials = append(denials, "UNDERAGE: idade mínima é 18 anos")
	}
	// RN-02: renda mensal mínima de R$ 1.000,00.
	if cmd.MonthlyIncome < minMonthlyIncome {
		denials = append(denials, "INSUFFICIENT_INCOME: renda mensal mínima é R$ 1.000,00")
	}
	// RN-03: solicitante com registro negativo é recusado.
	if cmd.HasNegativeRecord {
		denials = append(denials, "NEGATIVE_RECORD: solicitante possui registro negativo")
	}
	// RN-04: score mínimo de 500.
	if cmd.CreditScore < minCreditScore {
		denials = append(denials, "LOW_SCORE: score mínimo é 500")
	}
	// RN-05: comprometimento de renda não pode exceder 50%.
	if cmd.MonthlyIncome > 0 && cmd.MonthlyDebts/cmd.MonthlyIncome > maxCommitment {
		denials = append(denials, "OVERCOMMITTED: comprometimento de renda acima de 50%")
	}

	if len(denials) > 0 {
		return Response{Decision: DecisionDenied, ApprovedLimit: 0, Reasons: denials}
	}

	reasons := make([]string, 0, 2)

	// RN-06: limite base = renda mensal × fator do score.
	factor := scoreFactor(cmd.CreditScore)
	base := cmd.MonthlyIncome * float64(factor)
	reasons = append(reasons, fmt.Sprintf("score %d → fator %dx (limite base R$ %.2f)", cmd.CreditScore, factor, base))

	// RN-07: nunca aprova mais do que o solicitado.
	approved := base
	if cmd.RequestedLimit < approved {
		approved = cmd.RequestedLimit
		reasons = append(reasons, fmt.Sprintf("limitado ao valor solicitado (R$ %.2f)", cmd.RequestedLimit))
	}

	// RN-09: bônus de fidelidade de +20% para clientes com 12+ meses de relacionamento,
	// aplicado após a RN-07 e antes do teto da RN-08 (pode ultrapassar o solicitado).
	if cmd.LoyaltyMonths >= loyaltyBonusMinMonths {
		approved *= 1 + loyaltyBonusRate
		reasons = append(reasons, fmt.Sprintf("bônus de fidelidade +%.0f%% (cliente há %d meses)", loyaltyBonusRate*100, cmd.LoyaltyMonths))
	}

	// RN-08: teto absoluto de R$ 50.000,00 (aplicado por último).
	if approved > maxApprovedLimit {
		approved = maxApprovedLimit
		reasons = append(reasons, "limitado ao teto de R$ 50.000,00")
	}

	// Arredonda para centavos (representação monetária; evita ruído de ponto flutuante do bônus).
	approved = math.Round(approved*100) / 100

	return Response{Decision: DecisionApproved, ApprovedLimit: approved, Reasons: reasons}
}

// scoreFactor implementa a tabela de fator por score da RN-06.
// Score < 500 já foi recusado pela RN-04.
func scoreFactor(score int) int {
	switch {
	case score >= 800: // RN-06: 800+ → 3x
		return 3
	case score >= 700: // RN-06: 700–799 → 2x
		return 2
	default: // RN-06: 500–699 → 1x
		return 1
	}
}
