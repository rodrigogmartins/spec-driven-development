package fraud_screening

import (
	"context"
	"strings"
	"testing"
)

// Cada subteste cita a(s) RN-xx que cobre (rastreabilidade com a spec
// specs/features/triagem-antifraude.spec.md).
func TestHandle(t *testing.T) {
	h := NewHandler()
	ctx := context.Background()

	// approved é a base "sem sinais": mesmo país, valor baixo, pouca velocidade.
	approved := func() Command {
		return Command{Amount: 500, TransactionCountry: "BR", CustomerCountry: "BR", TransactionsLastHour: 1}
	}

	t.Run("RN-01: GIVEN cartão bloqueado WHEN tria THEN DENIED por CARD_BLOCKED", func(t *testing.T) {
		cmd := approved()
		cmd.CardBlocked = true
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionDenied, "CARD_BLOCKED")
	})

	t.Run("RN-02: GIVEN comerciante em blacklist WHEN tria THEN DENIED por MERCHANT_BLACKLISTED", func(t *testing.T) {
		cmd := approved()
		cmd.MerchantBlacklisted = true
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionDenied, "MERCHANT_BLACKLISTED")
	})

	t.Run("RN-03: GIVEN valor extremamente alto WHEN tria THEN DENIED por AMOUNT_TOO_HIGH", func(t *testing.T) {
		cmd := approved()
		cmd.Amount = 60000
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionDenied, "AMOUNT_TOO_HIGH")
	})

	t.Run("RN-04: GIVEN valor muito alto WHEN tria THEN REVIEW por HIGH_AMOUNT", func(t *testing.T) {
		cmd := approved()
		cmd.Amount = 15000
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionReview, "HIGH_AMOUNT")
	})

	t.Run("RN-05: GIVEN país divergente WHEN tria THEN REVIEW por COUNTRY_MISMATCH", func(t *testing.T) {
		cmd := approved()
		cmd.TransactionCountry = "US"
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionReview, "COUNTRY_MISMATCH")
	})

	t.Run("RN-06: GIVEN muitas transações na última hora WHEN tria THEN REVIEW por VELOCITY", func(t *testing.T) {
		cmd := approved()
		cmd.TransactionsLastHour = 4
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionReview, "VELOCITY")
	})

	t.Run("RN-07: GIVEN sinais de recusa e revisão juntos WHEN tria THEN DENIED com todos os motivos", func(t *testing.T) {
		// CAU-07: valor extremo (DENIED) + país divergente + velocidade (REVIEW) → mais severa vence
		cmd := Command{Amount: 60000, TransactionCountry: "US", CustomerCountry: "BR", TransactionsLastHour: 10}
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionDenied, "AMOUNT_TOO_HIGH")
		assertReason(t, resp, "COUNTRY_MISMATCH")
		assertReason(t, resp, "VELOCITY")
	})

	t.Run("RN-07: GIVEN nenhum sinal WHEN tria THEN APPROVED sem motivos", func(t *testing.T) {
		// CAU-08
		resp := h.Handle(ctx, approved())
		if resp.Decision != DecisionApproved {
			t.Fatalf("esperava APPROVED, obteve %s (reasons=%v)", resp.Decision, resp.Reasons)
		}
		if len(resp.Reasons) != 0 {
			t.Fatalf("esperava reasons vazio, obteve %v", resp.Reasons)
		}
	})

	t.Run("RN-04+RN-05: GIVEN valor alto e país divergente WHEN tria THEN REVIEW com os dois motivos", func(t *testing.T) {
		// CAU-09
		cmd := Command{Amount: 15000, TransactionCountry: "US", CustomerCountry: "BR", TransactionsLastHour: 1}
		resp := h.Handle(ctx, cmd)
		assertDecision(t, resp, DecisionReview, "HIGH_AMOUNT")
		assertReason(t, resp, "COUNTRY_MISMATCH")
	})
}

func assertDecision(t *testing.T, resp Response, want Decision, wantReasonCode string) {
	t.Helper()
	if resp.Decision != want {
		t.Fatalf("esperava %s, obteve %s (reasons=%v)", want, resp.Decision, resp.Reasons)
	}
	assertReason(t, resp, wantReasonCode)
}

func assertReason(t *testing.T, resp Response, wantReasonCode string) {
	t.Helper()
	for _, r := range resp.Reasons {
		if strings.HasPrefix(r, wantReasonCode) {
			return
		}
	}
	t.Fatalf("esperava motivo %q, obteve %v", wantReasonCode, resp.Reasons)
}
