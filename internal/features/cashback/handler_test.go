package cashback

import (
	"context"
	"testing"
)

// Cada subteste cita a(s) RN-xx que cobre (rastreabilidade com a spec
// specs/features/calculo-cashback.spec.md).
func TestHandle(t *testing.T) {
	h := NewHandler()
	ctx := context.Background()

	t.Run("RN-02+RN-03+RN-04: GIVEN supermercado e black WHEN calcula THEN 6% do valor", func(t *testing.T) {
		// CAU-01: 3% × 2 = 6% de R$ 100 = R$ 6,00
		resp := h.Handle(ctx, Command{PurchaseAmount: 100, Category: "supermercado", Tier: "black"})
		assertCashback(t, resp, 6.00)
	})

	t.Run("RN-03: GIVEN combustivel e gold WHEN calcula THEN 3% do valor", func(t *testing.T) {
		// CAU-02: 2% × 1,5 = 3% de R$ 100 = R$ 3,00
		resp := h.Handle(ctx, Command{PurchaseAmount: 100, Category: "combustivel", Tier: "gold"})
		assertCashback(t, resp, 3.00)
	})

	t.Run("RN-02: GIVEN restaurante e standard WHEN calcula THEN 1% base", func(t *testing.T) {
		// CAU-03: 1% de R$ 100 = R$ 1,00
		resp := h.Handle(ctx, Command{PurchaseAmount: 100, Category: "restaurante", Tier: "standard"})
		assertCashback(t, resp, 1.00)
	})

	t.Run("RN-04: GIVEN valor que gera fração de centavo WHEN calcula THEN arredonda half-up", func(t *testing.T) {
		// CAU-04: 1% de R$ 4,50 = R$ 0,045 → half-up → R$ 0,05
		resp := h.Handle(ctx, Command{PurchaseAmount: 4.50, Category: "outros", Tier: "standard"})
		assertCashback(t, resp, 0.05)
	})

	t.Run("RN-01: GIVEN compra abaixo de R$ 1,00 WHEN calcula THEN sem cashback", func(t *testing.T) {
		// CAU-05: R$ 0,99 → cashback 0
		resp := h.Handle(ctx, Command{PurchaseAmount: 0.99, Category: "supermercado", Tier: "black"})
		assertCashback(t, resp, 0)
	})

	t.Run("RN-01: GIVEN compra de exatamente R$ 1,00 WHEN calcula THEN é elegível", func(t *testing.T) {
		// CAU-06: R$ 1,00 é elegível → 1% = R$ 0,01
		resp := h.Handle(ctx, Command{PurchaseAmount: 1.00, Category: "outros", Tier: "standard"})
		assertCashback(t, resp, 0.01)
	})

	t.Run("RN-05: GIVEN cashback acima do espaço restante WHEN calcula THEN limita ao teto", func(t *testing.T) {
		// CAU-07: 4,5% de R$ 1000 = R$ 45,00, mas só restam R$ 5,00 até R$ 100 → R$ 5,00
		resp := h.Handle(ctx, Command{PurchaseAmount: 1000, Category: "supermercado", Tier: "gold", AccumulatedCashback: 95})
		assertCashback(t, resp, 5.00)
	})

	t.Run("RN-05: GIVEN teto mensal já atingido WHEN calcula THEN sem cashback", func(t *testing.T) {
		// CAU-08: acumulado R$ 100 → cashback 0
		resp := h.Handle(ctx, Command{PurchaseAmount: 100, Category: "supermercado", Tier: "black", AccumulatedCashback: 100})
		assertCashback(t, resp, 0)
	})
}

func assertCashback(t *testing.T, resp Response, want float64) {
	t.Helper()
	if resp.CashbackAmount != want {
		t.Fatalf("esperava cashback %.2f, obteve %.2f (reasons=%v)", want, resp.CashbackAmount, resp.Reasons)
	}
}
