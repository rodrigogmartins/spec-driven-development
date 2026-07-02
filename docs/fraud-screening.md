# Domínio: Triagem antifraude

> Specs: [triagem-antifraude](../specs/features/triagem-antifraude.spec.md)

## Visão geral

Avalia, de forma determinística e stateless, o risco de fraude de uma transação e decide entre
liberar (`APPROVED`), enviar para análise manual (`REVIEW`) ou recusar (`DENIED`). Recebe os
sinais da transação e do cliente e devolve a decisão e os motivos. Os sinais de estado
(bloqueio do cartão, blacklist, contador de velocidade) vêm prontos na entrada — nada é
persistido nem apurado aqui.

## Funcionalidades

### Triar transação  (spec: SPEC-fraud-screening-001)

- **Método/rota:** `POST /api/v1/fraud-screening`
- **Entrada (JSON):** `amount` (>0), `transactionCountry`, `customerCountry` (ambos não vazios),
  `transactionsLastHour` (>=0), `cardBlocked`, `merchantBlacklisted`
- **Saída:** `decision` (`APPROVED`/`REVIEW`/`DENIED`), `reasons[]`
- **Regras:** RN-01 a RN-07

## Regras de negócio

| Regra | Descrição | Spec |
|-------|-----------|------|
| RN-01 | Cartão bloqueado → `DENIED` (`CARD_BLOCKED`) | SPEC-fraud-screening-001 |
| RN-02 | Comerciante em blacklist → `DENIED` (`MERCHANT_BLACKLISTED`) | SPEC-fraud-screening-001 |
| RN-03 | Valor `>= R$ 50.000` → `DENIED` (`AMOUNT_TOO_HIGH`) | SPEC-fraud-screening-001 |
| RN-04 | Valor em `[R$ 10.000, R$ 50.000)` → `REVIEW` (`HIGH_AMOUNT`) | SPEC-fraud-screening-001 |
| RN-05 | País da transação ≠ país do cliente → `REVIEW` (`COUNTRY_MISMATCH`) | SPEC-fraud-screening-001 |
| RN-06 | Mais de 3 transações na última hora → `REVIEW` (`VELOCITY`) | SPEC-fraud-screening-001 |
| RN-07 | Devolve a decisão mais severa aplicável (`DENIED` > `REVIEW` > `APPROVED`), coletando todos os motivos; sem sinais → `APPROVED` | SPEC-fraud-screening-001 |

> As três decisões (`APPROVED`/`REVIEW`/`DENIED`) retornam `200` — não são erros HTTP.

## Exemplos (curl)

Aprovada (RN-07 — nenhum sinal):

```bash
curl -s localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' \
  -d '{"amount":500,"transactionCountry":"BR","customerCountry":"BR","transactionsLastHour":1,"cardBlocked":false,"merchantBlacklisted":false}'
# → {"decision":"APPROVED","reasons":[]}
```

Revisão por valor alto + país divergente (RN-04, RN-05):

```bash
curl -s localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' \
  -d '{"amount":15000,"transactionCountry":"US","customerCountry":"BR","transactionsLastHour":1,"cardBlocked":false,"merchantBlacklisted":false}'
# → {"decision":"REVIEW","reasons":["HIGH_AMOUNT: ...","COUNTRY_MISMATCH: ..."]}
```

Recusa direta por cartão bloqueado (RN-01):

```bash
curl -s localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' \
  -d '{"amount":100,"transactionCountry":"BR","customerCountry":"BR","transactionsLastHour":1,"cardBlocked":true,"merchantBlacklisted":false}'
# → {"decision":"DENIED","reasons":["CARD_BLOCKED: cartão bloqueado"]}
```

Mais severa vence (RN-07 — valor extremo recusa, mesmo com sinais de revisão):

```bash
curl -s localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' \
  -d '{"amount":60000,"transactionCountry":"US","customerCountry":"BR","transactionsLastHour":10,"cardBlocked":false,"merchantBlacklisted":false}'
# → decision DENIED, reasons com AMOUNT_TOO_HIGH, COUNTRY_MISMATCH e VELOCITY
```

Erro de contrato (validação):

```bash
curl -s -i localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' -d '{"amount":0}'
# → 400 {"error":{"code":"INVALID_REQUEST","message":"amount deve ser maior que zero"}}
```

## Erros

| Código            | Quando | HTTP |
|-------------------|--------|------|
| `INVALID_REQUEST` | body ausente/malformado; `amount <= 0`; `transactionCountry`/`customerCountry` vazios; `transactionsLastHour < 0` | 400 |
