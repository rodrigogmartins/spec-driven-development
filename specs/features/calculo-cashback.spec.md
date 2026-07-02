# Feature: Cálculo de cashback de uma compra

> **Spec ID:** SPEC-cashback-001
> **Status:** implemented  <!-- draft | approved | implemented -->
> **Módulo alvo:** `internal/features/cashback`
> **Entidades de domínio:** [[Cliente]] (ver [../domain/glossary.md](../domain/glossary.md))

## 1. Contexto de negócio

O programa de fidelidade devolve ao cliente uma fração do valor gasto como **cashback**. Esta
feature recebe os dados de uma compra e o cashback já acumulado no mês e calcula, de forma
determinística e stateless, quanto de cashback aquela compra gera — respeitando o percentual
da categoria, o multiplicador do tier do cliente e o teto mensal. É usada tanto na simulação
quanto no processamento de transações.

## 2. Regras de negócio (EARS)

_Ordem de avaliação: porta de elegibilidade (RN-01) → percentual base por categoria (RN-02) →
multiplicador do tier (RN-03) → cálculo e arredondamento (RN-04) → teto mensal (RN-05)._

- **RN-01:** IF o valor da compra `< R$ 1,00`, THEN THE SYSTEM SHALL não gerar cashback (`cashbackAmount = 0`) e encerrar o cálculo.
- **RN-02:** THE SYSTEM SHALL determinar o percentual base pela categoria da compra:

  | Categoria      | % base |
  |----------------|--------|
  | `supermercado` | 3%     |
  | `combustivel`  | 2%     |
  | `restaurante`  | 1%     |
  | `farmacia`     | 1%     |
  | `outros`       | 1%     |

- **RN-03:** THE SYSTEM SHALL aplicar o multiplicador do tier do cliente sobre o percentual base: `standard` = 1×, `gold` = 1,5×, `black` = 2×. O resultado é o **percentual efetivo**.
- **RN-04:** THE SYSTEM SHALL calcular o cashback = `valor da compra × percentual efetivo`, arredondado a 2 casas decimais com **half-up** (R$ 0,045 → R$ 0,05).
- **RN-05:** THE SYSTEM SHALL conceder `min(cashback calculado, R$ 100,00 − cashback acumulado no mês)`, garantindo que o acumulado mensal **nunca** excede `R$ 100,00`. Se o acumulado já for `>= R$ 100,00`, o cashback concedido é `0`.

  _Percentual efetivo resultante de RN-02 + RN-03:_

  | Categoria      | standard (1×) | gold (1,5×) | black (2×) |
  |----------------|---------------|-------------|------------|
  | `supermercado` | 3%            | 4,5%        | 6%         |
  | `combustivel`  | 2%            | 3%          | 4%         |
  | demais (1%)    | 1%            | 1,5%        | 2%         |

## 3. API / Contrato

| Item    | Valor |
|---------|-------|
| Método  | `POST` |
| Rota    | `/api/v1/cashback` |
| Auth    | nenhuma (POC) |

**Entrada (body JSON):**

```
purchaseAmount       float   obrigatório, > 0
category             string  obrigatório, enum: supermercado | combustivel | restaurante | farmacia | outros
tier                 string  obrigatório, enum: standard | gold | black
accumulatedCashback  float   opcional (default 0), >= 0 — cashback já acumulado no mês
```

**Saída (sucesso, 200):**

```json
{
  "cashbackAmount": 6.00,
  "effectiveRate": 0.06,
  "reasons": ["supermercado 3% × black 2x = 6% (R$ 6.00)"]
}
```

Compras inelegíveis (valor `< R$ 1,00`) ou com teto mensal já atingido também respondem `200`,
com `cashbackAmount: 0` e o motivo em `reasons` — é um resultado de negócio válido, não um erro.

## 4. Casos de uso (Given/When/Then)

- **CAU-01 (RN-02, RN-03, RN-04):** GIVEN `amount=100, category=supermercado, tier=black, accumulated=0` WHEN calcula THEN `200` com `cashbackAmount=6.00` (3% × 2 = 6%).
- **CAU-02 (RN-03):** GIVEN `amount=100, category=combustivel, tier=gold, accumulated=0` WHEN calcula THEN `cashbackAmount=3.00` (2% × 1,5 = 3%).
- **CAU-03 (RN-02):** GIVEN `amount=100, category=restaurante, tier=standard, accumulated=0` WHEN calcula THEN `cashbackAmount=1.00` (1% base).
- **CAU-04 (RN-04):** GIVEN `amount=4.50, category=outros, tier=standard, accumulated=0` WHEN calcula THEN `cashbackAmount=0.05` (0,045 → half-up → 0,05).
- **CAU-05 (RN-01):** GIVEN `amount=0.99, category=supermercado, tier=black` WHEN calcula THEN `cashbackAmount=0` (abaixo de R$ 1,00).
- **CAU-06 (RN-01):** GIVEN `amount=1.00, category=outros, tier=standard` WHEN calcula THEN `cashbackAmount=0.01` (exatamente R$ 1,00 é elegível).
- **CAU-07 (RN-05):** GIVEN `amount=1000, category=supermercado, tier=gold, accumulated=95` WHEN calcula THEN `cashbackAmount=5.00` (4,5% = R$ 45,00, mas só restam R$ 5,00 até o teto).
- **CAU-08 (RN-05):** GIVEN `amount=100, category=supermercado, tier=black, accumulated=100` WHEN calcula THEN `cashbackAmount=0` (teto mensal já atingido).
- **CAU-09 (erro):** GIVEN `tier=platinum` WHEN calcula THEN `400` com `INVALID_REQUEST` (tier fora do enum).
- **CAU-10 (erro):** GIVEN `category=joalheria` WHEN calcula THEN `400` com `INVALID_REQUEST` (categoria fora do enum).
- **CAU-11 (erro):** GIVEN `amount=0` WHEN calcula THEN `400` com `INVALID_REQUEST` (`purchaseAmount` deve ser `> 0`).

## 5. Erros de domínio

| Código            | Quando ocorre                                                                 | HTTP | Regra |
|-------------------|-------------------------------------------------------------------------------|------|-------|
| `INVALID_REQUEST` | body ausente/malformado; `purchaseAmount <= 0`; `accumulatedCashback < 0`; `category` fora do enum; `tier` fora do enum | 400  | RN-02, RN-03 |

_Os resultados de negócio (`cashbackAmount = 0` por valor abaixo do mínimo ou teto atingido)
NÃO são erros HTTP: retornam `200`._

## 6. Fora de escopo

- Persistência da transação ou do acumulado mensal (stateless; o acumulado vem na entrada).
- Reset/contabilização do acumulado por virada de mês (o chamador fornece o valor já acumulado).
- Estorno/cancelamento de cashback de compras anteriores.
- Conversão de moeda (sempre BRL).
- Autenticação / multi-tenant.
- Regras promocionais sazonais (multiplicadores temporários, campanhas).

## 7. Rastreabilidade

- **Implementação:** `internal/features/cashback/handler.go`, `internal/features/cashback/http.go` (wiring em `main.go`)
- **Testes:** `internal/features/cashback/handler_test.go`, `internal/features/cashback/http_test.go`
- **Doc:** [docs/cashback.md](../../docs/cashback.md)
- **Cobertura de regras:** RN-01 ✓ · RN-02 ✓ · RN-03 ✓ · RN-04 ✓ · RN-05 ✓
