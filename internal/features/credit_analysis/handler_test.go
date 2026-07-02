package credit_analysis

import (
	"context"
	"strings"
	"testing"
)

// Cada subteste cita a(s) RN-xx que cobre (rastreabilidade com a spec
// specs/features/analise-credito.spec.md).
func TestHandle(t *testing.T) {
	h := NewHandler()
	ctx := context.Background()

	t.Run("RN-01: GIVEN menor de 18 anos WHEN analisa THEN DENIED por UNDERAGE", func(t *testing.T) {
		resp := h.Handle(ctx, Command{Age: 17, MonthlyIncome: 5000, CreditScore: 800, RequestedLimit: 1000})
		assertDenied(t, resp, "UNDERAGE")
	})

	t.Run("RN-02: GIVEN renda abaixo do mínimo WHEN analisa THEN DENIED por INSUFFICIENT_INCOME", func(t *testing.T) {
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 500, CreditScore: 800, RequestedLimit: 1000})
		assertDenied(t, resp, "INSUFFICIENT_INCOME")
	})

	t.Run("RN-03: GIVEN registro negativo WHEN analisa THEN DENIED por NEGATIVE_RECORD", func(t *testing.T) {
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 800, HasNegativeRecord: true, RequestedLimit: 1000})
		assertDenied(t, resp, "NEGATIVE_RECORD")
	})

	t.Run("RN-04: GIVEN score abaixo de 500 WHEN analisa THEN DENIED por LOW_SCORE", func(t *testing.T) {
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 400, RequestedLimit: 1000})
		assertDenied(t, resp, "LOW_SCORE")
	})

	t.Run("RN-05: GIVEN comprometimento acima de 50% WHEN analisa THEN DENIED por OVERCOMMITTED", func(t *testing.T) {
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 800, MonthlyDebts: 3000, RequestedLimit: 1000})
		assertDenied(t, resp, "OVERCOMMITTED")
	})

	t.Run("RN-06: GIVEN score 720 e renda 5000 WHEN analisa THEN limite base usa fator 2x", func(t *testing.T) {
		// base = 5000 * 2 = 10000, solicitado 15000 → aprova 10000 (CAU-01)
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 720, MonthlyDebts: 1000, RequestedLimit: 15000})
		assertApproved(t, resp, 10000)
	})

	t.Run("RN-07: GIVEN solicitado menor que a base WHEN analisa THEN aprova o solicitado", func(t *testing.T) {
		// base = 5000 * 3 = 15000, solicitado 3000 → aprova 3000 (CAU-02)
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 800, RequestedLimit: 3000})
		assertApproved(t, resp, 3000)
	})

	t.Run("RN-08: GIVEN base acima do teto WHEN analisa THEN aprova no máximo 50000", func(t *testing.T) {
		// base = 30000 * 3 = 90000, solicitado 100000 → teto 50000 (CAU-03)
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 30000, CreditScore: 800, RequestedLimit: 100000})
		assertApproved(t, resp, 50000)
	})

	t.Run("RN-02+RN-04: GIVEN renda baixa e score baixo WHEN analisa THEN DENIED com os dois motivos", func(t *testing.T) {
		// CAU-06: coleta múltiplos motivos
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 500, CreditScore: 400, RequestedLimit: 1000})
		assertDenied(t, resp, "INSUFFICIENT_INCOME")
		assertDenied(t, resp, "LOW_SCORE")
	})

	t.Run("RN-09: GIVEN cliente fiel (12 meses) WHEN analisa THEN bônus eleva acima do solicitado", func(t *testing.T) {
		// CAU-07: base 10000 → min(8000)=8000 → +20% = 9600 (acima do solicitado)
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 720, RequestedLimit: 8000, LoyaltyMonths: 12})
		assertApproved(t, resp, 9600)
	})

	t.Run("RN-09: GIVEN bônus que ultrapassa o teto WHEN analisa THEN limita ao teto", func(t *testing.T) {
		// CAU-08: min(60000,45000)=45000 → +20% = 54000 → teto 50000
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 20000, CreditScore: 800, RequestedLimit: 45000, LoyaltyMonths: 24})
		assertApproved(t, resp, 50000)
	})

	t.Run("RN-09: GIVEN cliente com menos de 12 meses WHEN analisa THEN sem bônus", func(t *testing.T) {
		// CAU-09: loyaltyMonths < 12 → não aplica bônus
		resp := h.Handle(ctx, Command{Age: 30, MonthlyIncome: 5000, CreditScore: 720, RequestedLimit: 8000, LoyaltyMonths: 6})
		assertApproved(t, resp, 8000)
	})
}

func assertApproved(t *testing.T, resp Response, wantLimit float64) {
	t.Helper()
	if resp.Decision != DecisionApproved {
		t.Fatalf("esperava APPROVED, obteve %s (reasons=%v)", resp.Decision, resp.Reasons)
	}
	if resp.ApprovedLimit != wantLimit {
		t.Fatalf("esperava limite %.2f, obteve %.2f", wantLimit, resp.ApprovedLimit)
	}
}

func assertDenied(t *testing.T, resp Response, wantReasonCode string) {
	t.Helper()
	if resp.Decision != DecisionDenied {
		t.Fatalf("esperava DENIED, obteve %s (reasons=%v)", resp.Decision, resp.Reasons)
	}
	for _, r := range resp.Reasons {
		if strings.HasPrefix(r, wantReasonCode) {
			return
		}
	}
	t.Fatalf("esperava motivo %q, obteve %v", wantReasonCode, resp.Reasons)
}
