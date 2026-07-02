# Domínio: Análise de crédito

> Specs: [analise-credito](../specs/features/analise-credito.spec.md)

## Visão geral

Decide, de forma determinística e stateless, se um solicitante é aprovado para crédito e qual
limite conceder. Recebe os dados do solicitante e retorna a decisão, o limite aprovado e os
motivos. Usado em simulações e no fluxo de onboarding.

## Funcionalidades

### Analisar crédito  (spec: SPEC-credit-analysis-001)

- **Método/rota:** `POST /api/v1/credit-analysis`
- **Entrada (JSON):** `age`, `monthlyIncome` (>0), `creditScore`, `monthlyDebts` (>=0),
  `hasNegativeRecord`, `requestedLimit` (>0), `loyaltyMonths` (opcional, default 0)
- **Saída:** `decision` (`APPROVED`/`DENIED`), `approvedLimit`, `reasons[]`
- **Regras:** RN-01 a RN-09

## Regras de negócio

| Regra | Descrição | Spec |
|-------|-----------|------|
| RN-01 | Idade `< 18` → recusa (`UNDERAGE`) | SPEC-credit-analysis-001 |
| RN-02 | Renda mensal `< R$ 1.000` → recusa (`INSUFFICIENT_INCOME`) | SPEC-credit-analysis-001 |
| RN-03 | Registro negativo → recusa (`NEGATIVE_RECORD`) | SPEC-credit-analysis-001 |
| RN-04 | Score `< 500` → recusa (`LOW_SCORE`) | SPEC-credit-analysis-001 |
| RN-05 | Comprometimento (`debts/income`) `> 50%` → recusa (`OVERCOMMITTED`) | SPEC-credit-analysis-001 |
| RN-06 | Limite base = `renda × fator`; fator: 500–699→1×, 700–799→2×, 800+→3× | SPEC-credit-analysis-001 |
| RN-07 | Limita a `min(base, requestedLimit)` — nunca mais que o solicitado (exceto bônus RN-09) | SPEC-credit-analysis-001 |
| RN-09 | `loyaltyMonths >= 12` → bônus de `+20%` após a RN-07 e antes do teto; **pode exceder o solicitado** | SPEC-credit-analysis-001 |
| RN-08 | Teto de `R$ 50.000` no limite aprovado (aplicado por último) | SPEC-credit-analysis-001 |

> Recusas de negócio retornam `200` com `decision: "DENIED"` — não são erros HTTP.

## Exemplos (curl)

Aprovado (RN-06 fator 2×, RN-07 limitado à base):

```bash
curl -s localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' \
  -d '{"age":25,"monthlyIncome":5000,"creditScore":720,"monthlyDebts":1000,"hasNegativeRecord":false,"requestedLimit":15000}'
# → {"decision":"APPROVED","approvedLimit":10000,"reasons":["score 720 → fator 2x (limite base R$ 10000.00)"]}
```

Aprovado com bônus de fidelidade (RN-09 — pode exceder o solicitado):

```bash
curl -s localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' \
  -d '{"age":30,"monthlyIncome":5000,"creditScore":720,"monthlyDebts":0,"hasNegativeRecord":false,"requestedLimit":8000,"loyaltyMonths":12}'
# → approvedLimit 9600 (base 10000 → min(8000) → +20%), acima do solicitado
```

Aprovado no teto (RN-08):

```bash
curl -s localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' \
  -d '{"age":40,"monthlyIncome":30000,"creditScore":800,"monthlyDebts":0,"hasNegativeRecord":false,"requestedLimit":100000}'
# → approvedLimit 50000
```

Recusado por comprometimento (RN-05):

```bash
curl -s localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' \
  -d '{"age":30,"monthlyIncome":5000,"creditScore":800,"monthlyDebts":3000,"hasNegativeRecord":false,"requestedLimit":10000}'
# → {"decision":"DENIED","approvedLimit":0,"reasons":["OVERCOMMITTED: ..."]}
```

Erro de contrato (RN-: validação):

```bash
curl -s -i localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' -d '{}'
# → 400 {"error":{"code":"INVALID_REQUEST","message":"monthlyIncome deve ser maior que zero"}}
```

## Erros

| Código            | Quando | HTTP |
|-------------------|--------|------|
| `INVALID_REQUEST` | body ausente/malformado ou `monthlyIncome <= 0` | 400 |
