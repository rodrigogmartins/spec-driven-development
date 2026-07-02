package fraud_screening

import (
	"context"
	"fmt"
)

// Decision é o resultado da triagem antifraude, em ordem crescente de severidade.
type Decision string

const (
	DecisionApproved Decision = "APPROVED"
	DecisionReview   Decision = "REVIEW"
	DecisionDenied   Decision = "DENIED"
)

// severity ordena as decisões para a regra "mais severa vence" (RN-07).
func (d Decision) severity() int {
	switch d {
	case DecisionDenied:
		return 2
	case DecisionReview:
		return 1
	default:
		return 0
	}
}

// Parâmetros das regras de negócio. Ver specs/features/triagem-antifraude.spec.md.
const (
	reviewAmountThreshold  = 10000.0 // RN-04: valor "muito alto" → revisão
	denyAmountThreshold    = 50000.0 // RN-03: valor "extremamente alto" → recusa
	velocityReviewMaxPerHr = 3       // RN-06: acima disso → revisão
)

// Command é a entrada da triagem (camada de negócio).
type Command struct {
	Amount               float64
	TransactionCountry   string
	CustomerCountry      string
	TransactionsLastHour int
	CardBlocked          bool
	MerchantBlacklisted  bool
}

// Response é o resultado da triagem.
type Response struct {
	Decision Decision `json:"decision"`
	Reasons  []string `json:"reasons"`
}

// Handler contém a lógica de negócio da triagem antifraude.
type Handler struct{}

// NewHandler cria o handler de negócio.
func NewHandler() *Handler { return &Handler{} }

// Handle avalia todos os sinais, coleta os motivos e devolve a decisão mais severa (RN-07).
func (h *Handler) Handle(_ context.Context, cmd Command) Response {
	reasons := make([]string, 0, 3)
	decision := DecisionApproved

	// raise eleva a decisão para a mais severa entre a atual e a candidata (RN-07).
	raise := func(candidate Decision, reason string) {
		reasons = append(reasons, reason)
		if candidate.severity() > decision.severity() {
			decision = candidate
		}
	}

	// RN-01: cartão bloqueado → recusa.
	if cmd.CardBlocked {
		raise(DecisionDenied, "CARD_BLOCKED: cartão bloqueado")
	}
	// RN-02: comerciante em blacklist → recusa.
	if cmd.MerchantBlacklisted {
		raise(DecisionDenied, "MERCHANT_BLACKLISTED: comerciante em blacklist")
	}
	// RN-03: valor >= R$ 50.000,00 → recusa.
	if cmd.Amount >= denyAmountThreshold {
		raise(DecisionDenied, fmt.Sprintf("AMOUNT_TOO_HIGH: valor R$ %.2f >= R$ 50.000,00", cmd.Amount))
	} else if cmd.Amount >= reviewAmountThreshold {
		// RN-04: valor em [R$ 10.000,00, R$ 50.000,00) → revisão.
		raise(DecisionReview, fmt.Sprintf("HIGH_AMOUNT: valor R$ %.2f entre R$ 10.000,00 e R$ 50.000,00", cmd.Amount))
	}
	// RN-05: país da transação difere do país do cliente → revisão.
	if cmd.TransactionCountry != cmd.CustomerCountry {
		raise(DecisionReview, fmt.Sprintf("COUNTRY_MISMATCH: transação em %s, cliente em %s", cmd.TransactionCountry, cmd.CustomerCountry))
	}
	// RN-06: mais de 3 transações na última hora → revisão.
	if cmd.TransactionsLastHour > velocityReviewMaxPerHr {
		raise(DecisionReview, fmt.Sprintf("VELOCITY: %d transações na última hora (> %d)", cmd.TransactionsLastHour, velocityReviewMaxPerHr))
	}

	// RN-07: sem nenhum sinal, a decisão permanece APPROVED com reasons vazio.
	return Response{Decision: decision, Reasons: reasons}
}
