# Feature: Análise de crédito (simulação de limite)

> **Spec ID:** SPEC-credit-analysis-001
> **Status:** implemented
> **Módulo alvo:** `internal/features/credit_analysis`
> **Entidades de domínio:** [[Cliente]], [[CreditLine]] (ver [../domain/glossary.md](../domain/glossary.md))

## 1. Contexto de negócio

Antes de emitir um cartão, o negócio precisa decidir se aprova o solicitante e, em caso
positivo, qual limite conceder. Esta feature recebe os dados do solicitante e retorna a
decisão (`APPROVED`/`DENIED`), o limite aprovado e os motivos — de forma determinística, para
ser usada em simulações e no fluxo de onboarding.

## 2. Regras de negócio (EARS)

_Portões de recusa (RN-01..RN-05) são avaliados primeiro; todos os motivos aplicáveis são
retornados. Aprovados seguem para o cálculo de limite (RN-06..RN-09), nesta ordem:
base (RN-06) → limita ao solicitado (RN-07) → bônus de fidelidade (RN-09) → teto (RN-08)._

- **RN-01:** IF a idade do solicitante `< 18`, THEN THE SYSTEM SHALL recusar com motivo `UNDERAGE`.
- **RN-02:** IF a renda mensal `< R$ 1.000,00`, THEN THE SYSTEM SHALL recusar com motivo `INSUFFICIENT_INCOME`.
- **RN-03:** IF o solicitante possui registro negativo, THEN THE SYSTEM SHALL recusar com motivo `NEGATIVE_RECORD`.
- **RN-04:** IF o score de crédito `< 500`, THEN THE SYSTEM SHALL recusar com motivo `LOW_SCORE`.
- **RN-05:** IF o comprometimento de renda (`monthlyDebts / monthlyIncome`) `> 50%`, THEN THE SYSTEM SHALL recusar com motivo `OVERCOMMITTED`.
- **RN-06:** WHEN o solicitante passa por todos os portões, THE SYSTEM SHALL calcular o limite base = `monthlyIncome × fator`, onde o fator depende do score:

  | Score        | Fator |
  |--------------|-------|
  | 500–699      | 1×    |
  | 700–799      | 2×    |
  | 800 ou mais  | 3×    |

- **RN-07:** THE SYSTEM SHALL limitar a `min(limite base, requestedLimit)` — nunca mais do que o solicitado, **exceto** pelo bônus de fidelidade da RN-09, aplicado depois.
- **RN-09:** WHERE o solicitante é cliente há 12 meses ou mais (`loyaltyMonths >= 12`), THE SYSTEM SHALL aplicar bônus de `+20%` sobre o limite resultante da RN-07, **após** a RN-07 e **antes** do teto da RN-08. O bônus pode elevar o limite acima do solicitado, respeitando sempre o teto da RN-08.
- **RN-08:** THE SYSTEM SHALL garantir o teto de `R$ 50.000,00`; o limite aprovado nunca o excede (aplicado por último).

## 3. API / Contrato

| Item    | Valor |
|---------|-------|
| Método  | `POST` |
| Rota    | `/api/v1/credit-analysis` |
| Auth    | nenhuma (POC) |

**Entrada (body JSON):**

```
age                int      obrigatório
monthlyIncome      float    obrigatório, > 0
creditScore        int      obrigatório
monthlyDebts       float    obrigatório, >= 0
hasNegativeRecord  bool     obrigatório
requestedLimit     float    obrigatório, > 0
loyaltyMonths      int      opcional (default 0), >= 0 — meses de relacionamento do cliente
```

**Saída (sucesso, 200):**

```json
{
  "decision": "APPROVED",
  "approvedLimit": 10000.00,
  "reasons": ["score 720 → fator 2x (limite base R$ 10000.00)"]
}
```

Uma recusa também responde `200` (é um resultado de negócio válido), com
`decision: "DENIED"`, `approvedLimit: 0` e os motivos em `reasons`.

## 4. Casos de uso (Given/When/Then)

- **CAU-01 (RN-06, RN-07):** GIVEN `income=5000, score=720, debts=1000, requested=15000` WHEN analisa THEN `APPROVED` com `approvedLimit=10000` (base 2× = 10000 < solicitado).
- **CAU-02 (RN-07):** GIVEN `income=5000, score=800, requested=3000` WHEN analisa THEN `APPROVED` com `approvedLimit=3000` (limitado ao solicitado).
- **CAU-03 (RN-08):** GIVEN `income=30000, score=800, requested=100000` WHEN analisa THEN `APPROVED` com `approvedLimit=50000` (teto).
- **CAU-04 (RN-01):** GIVEN `age=17` WHEN analisa THEN `DENIED` com motivo `UNDERAGE`.
- **CAU-05 (RN-05):** GIVEN `income=5000, debts=3000` (60%) WHEN analisa THEN `DENIED` com motivo `OVERCOMMITTED`.
- **CAU-06 (RN-02, RN-04):** GIVEN `income=500, score=400` WHEN analisa THEN `DENIED` com motivos `INSUFFICIENT_INCOME` e `LOW_SCORE`.
- **CAU-07 (RN-09):** GIVEN `income=5000, score=720, requested=8000, loyaltyMonths=12` WHEN analisa THEN `APPROVED` com `approvedLimit=9600` (base 10000 → min(8000)=8000 → +20% = 9600, **acima do solicitado**).
- **CAU-08 (RN-09, RN-08):** GIVEN `income=20000, score=800, requested=45000, loyaltyMonths=24` WHEN analisa THEN `APPROVED` com `approvedLimit=50000` (min(60000,45000)=45000 → +20% = 54000 → teto 50000).
- **CAU-09 (RN-09):** GIVEN `income=5000, score=720, requested=8000, loyaltyMonths=6` WHEN analisa THEN `APPROVED` com `approvedLimit=8000` (sem bônus: `loyaltyMonths < 12`).

## 5. Erros de domínio

| Código            | Quando ocorre                                  | HTTP |
|-------------------|------------------------------------------------|------|
| `INVALID_REQUEST` | body ausente/malformado ou `monthlyIncome <= 0`| 400  |

_As recusas de negócio (`UNDERAGE`, `INSUFFICIENT_INCOME`, …) NÃO são erros HTTP: retornam
`200` com `decision: "DENIED"`._

## 6. Fora de escopo

- Persistência da análise (stateless; nada gravado).
- Reanálise, contraproposta ou ajuste manual de limite.
- Conversão de moeda (sempre BRL).
- Autenticação / multi-tenant.

## 7. Rastreabilidade

- **Implementação:** `internal/features/credit_analysis/handler.go`, `http.go`
- **Testes:** `internal/features/credit_analysis/handler_test.go`
- **Doc:** [docs/credit-analysis.md](../../docs/credit-analysis.md)
- **Cobertura de regras:** RN-01 ✓ · RN-02 ✓ · RN-03 ✓ · RN-04 ✓ · RN-05 ✓ · RN-06 ✓ · RN-07 ✓ · RN-08 ✓ · RN-09 ✓
