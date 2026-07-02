# Domínio: Cashback

> Specs: [calculo-cashback](../specs/features/calculo-cashback.spec.md)

## Visão geral

Calcula, de forma determinística e stateless, quanto de cashback uma compra gera. Recebe o
valor da compra, a categoria, o tier do cliente e o cashback já acumulado no mês, e devolve o
valor concedido, o percentual efetivo e os motivos. O acumulado mensal é fornecido pelo
chamador — nada é persistido aqui.

## Funcionalidades

### Calcular cashback de uma compra  (spec: SPEC-cashback-001)

- **Método/rota:** `POST /api/v1/cashback`
- **Entrada (JSON):** `purchaseAmount` (>0), `category` (enum), `tier` (enum),
  `accumulatedCashback` (opcional, default 0, >=0)
- **Saída:** `cashbackAmount`, `effectiveRate`, `reasons[]`
- **Regras:** RN-01 a RN-05

## Regras de negócio

| Regra | Descrição | Spec |
|-------|-----------|------|
| RN-01 | Compra `< R$ 1,00` → sem cashback (`cashbackAmount = 0`) | SPEC-cashback-001 |
| RN-02 | Percentual base por categoria: `supermercado` 3%, `combustivel` 2%, `restaurante`/`farmacia`/`outros` 1% | SPEC-cashback-001 |
| RN-03 | Multiplicador do tier sobre o percentual base: `standard` 1×, `gold` 1,5×, `black` 2× | SPEC-cashback-001 |
| RN-04 | Cashback = `valor × percentual efetivo`, arredondado a 2 casas (half-up) | SPEC-cashback-001 |
| RN-05 | Concede `min(calculado, R$ 100 − acumulado)`; acumulado mensal nunca excede R$ 100 | SPEC-cashback-001 |

Percentual efetivo (RN-02 × RN-03):

| Categoria      | standard (1×) | gold (1,5×) | black (2×) |
|----------------|---------------|-------------|------------|
| `supermercado` | 3%            | 4,5%        | 6%         |
| `combustivel`  | 2%            | 3%          | 4%         |
| demais (1%)    | 1%            | 1,5%        | 2%         |

> Compra abaixo do mínimo ou teto mensal já atingido retornam `200` com `cashbackAmount: 0`
> — não são erros HTTP.

## Exemplos (curl)

Supermercado + cliente black (RN-02 × RN-03, 6%):

```bash
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"supermercado","tier":"black"}'
# → {"cashbackAmount":6,"effectiveRate":0.06,"reasons":["supermercado 3% × black 2x = 6% (R$ 6.00)"]}
```

Limitado ao teto mensal (RN-05 — concede parcial até R$ 100):

```bash
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":1000,"category":"supermercado","tier":"gold","accumulatedCashback":95}'
# → cashbackAmount 5 (4,5% = R$ 45,00, mas só restavam R$ 5,00 até o teto)
```

Compra abaixo do mínimo (RN-01 — resultado de negócio, 200):

```bash
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":0.99,"category":"supermercado","tier":"black"}'
# → {"cashbackAmount":0,"effectiveRate":0,"reasons":["compra abaixo de R$ 1,00 não gera cashback"]}
```

Erro de contrato — categoria fora do enum (RN-02):

```bash
curl -s -i localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"joalheria","tier":"black"}'
# → 400 {"error":{"code":"INVALID_REQUEST","message":"category inválida: use supermercado, combustivel, restaurante, farmacia ou outros"}}
```

## Erros

| Código            | Quando | HTTP |
|-------------------|--------|------|
| `INVALID_REQUEST` | body ausente/malformado; `purchaseAmount <= 0`; `accumulatedCashback < 0`; `category` ou `tier` fora do enum | 400 |
