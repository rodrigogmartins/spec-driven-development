# Feature: Triagem antifraude de uma transação

> **Spec ID:** SPEC-fraud-screening-001
> **Status:** implemented  <!-- draft | approved | implemented -->
> **Módulo alvo:** `internal/features/fraud_screening`
> **Entidades de domínio:** [[Cliente]] (ver [../domain/glossary.md](../domain/glossary.md))

## 1. Contexto de negócio

Antes de autorizar uma transação, o negócio precisa avaliar o risco de fraude e decidir entre
liberar (`APPROVED`), enviar para análise manual (`REVIEW`) ou recusar (`DENIED`). Esta feature
recebe os sinais da transação e do cliente e retorna a decisão e os motivos — de forma
determinística e stateless, para uso no fluxo de autorização e em simulações.

## 2. Regras de negócio (EARS)

_A decisão é a **mais severa** aplicável (`DENIED` > `REVIEW` > `APPROVED`). O sistema avalia
todos os sinais, coleta todos os motivos e devolve a decisão mais severa entre eles._

- **RN-01:** IF o cartão está bloqueado, THEN THE SYSTEM SHALL recusar com motivo `CARD_BLOCKED`.
- **RN-02:** IF o comerciante está em blacklist, THEN THE SYSTEM SHALL recusar com motivo `MERCHANT_BLACKLISTED`.
- **RN-03:** IF o valor da transação `>= R$ 50.000,00`, THEN THE SYSTEM SHALL recusar com motivo `AMOUNT_TOO_HIGH`.
- **RN-04:** WHERE o valor da transação `>= R$ 10.000,00` e `< R$ 50.000,00`, THE SYSTEM SHALL sinalizar revisão com motivo `HIGH_AMOUNT`.
- **RN-05:** IF o país da transação difere do país do cliente, THEN THE SYSTEM SHALL sinalizar revisão com motivo `COUNTRY_MISMATCH`.
- **RN-06:** IF o número de transações do cliente na última hora `> 3`, THEN THE SYSTEM SHALL sinalizar revisão com motivo `VELOCITY`.
- **RN-07:** THE SYSTEM SHALL devolver a decisão mais severa aplicável (`DENIED` > `REVIEW` > `APPROVED`); na ausência de qualquer sinal de recusa ou revisão, SHALL aprovar (`APPROVED`).

  | Sinal presente                                   | Contribui com |
  |--------------------------------------------------|---------------|
  | cartão bloqueado (RN-01)                         | `DENIED`      |
  | comerciante em blacklist (RN-02)                 | `DENIED`      |
  | valor `>= 50.000` (RN-03)                        | `DENIED`      |
  | valor em `[10.000, 50.000)` (RN-04)              | `REVIEW`      |
  | país divergente (RN-05)                          | `REVIEW`      |
  | `> 3` transações/última hora (RN-06)             | `REVIEW`      |
  | nenhum dos acima (RN-07)                         | `APPROVED`    |

## 3. API / Contrato

| Item    | Valor |
|---------|-------|
| Método  | `POST` |
| Rota    | `/api/v1/fraud-screening` |
| Auth    | nenhuma (POC) |

**Entrada (body JSON):**

```
amount               float   obrigatório, > 0
transactionCountry   string  obrigatório, não vazio (código de país, ex.: "BR")
customerCountry      string  obrigatório, não vazio (código de país, ex.: "BR")
transactionsLastHour int     obrigatório, >= 0
cardBlocked          bool    obrigatório
merchantBlacklisted  bool    obrigatório
```

**Saída (sucesso, 200):**

```json
{
  "decision": "REVIEW",
  "reasons": ["HIGH_AMOUNT: valor R$ 15000.00 entre R$ 10.000,00 e R$ 50.000,00"]
}
```

`APPROVED`, `REVIEW` e `DENIED` são resultados de negócio válidos — todos respondem `200`. Uma
aprovação tem `reasons` vazio.

## 4. Casos de uso (Given/When/Then)

- **CAU-01 (RN-01):** GIVEN `cardBlocked=true` WHEN tria THEN `DENIED` com motivo `CARD_BLOCKED`.
- **CAU-02 (RN-02):** GIVEN `merchantBlacklisted=true` WHEN tria THEN `DENIED` com motivo `MERCHANT_BLACKLISTED`.
- **CAU-03 (RN-03):** GIVEN `amount=60000` WHEN tria THEN `DENIED` com motivo `AMOUNT_TOO_HIGH`.
- **CAU-04 (RN-04):** GIVEN `amount=15000`, mesmo país, `transactionsLastHour=1` WHEN tria THEN `REVIEW` com motivo `HIGH_AMOUNT`.
- **CAU-05 (RN-05):** GIVEN `amount=100, transactionCountry="US", customerCountry="BR"` WHEN tria THEN `REVIEW` com motivo `COUNTRY_MISMATCH`.
- **CAU-06 (RN-06):** GIVEN `transactionsLastHour=4`, mesmo país, `amount=100` WHEN tria THEN `REVIEW` com motivo `VELOCITY`.
- **CAU-07 (RN-07):** GIVEN `amount=60000`, país divergente e `transactionsLastHour=10` WHEN tria THEN `DENIED` (mais severa vence), com `reasons` contendo `AMOUNT_TOO_HIGH`, `COUNTRY_MISMATCH` e `VELOCITY`.
- **CAU-08 (RN-07):** GIVEN `amount=500`, mesmo país, `transactionsLastHour=1`, `cardBlocked=false`, `merchantBlacklisted=false` WHEN tria THEN `APPROVED` com `reasons` vazio.
- **CAU-09 (RN-04, RN-05):** GIVEN `amount=15000` e país divergente WHEN tria THEN `REVIEW` com motivos `HIGH_AMOUNT` e `COUNTRY_MISMATCH`.
- **CAU-10 (erro):** GIVEN `amount=0` WHEN tria THEN `400` com `INVALID_REQUEST`.
- **CAU-11 (erro):** GIVEN `customerCountry=""` WHEN tria THEN `400` com `INVALID_REQUEST`.

## 5. Erros de domínio

| Código            | Quando ocorre                                                                                       | HTTP | Regra |
|-------------------|-----------------------------------------------------------------------------------------------------|------|-------|
| `INVALID_REQUEST` | body ausente/malformado; `amount <= 0`; `transactionCountry`/`customerCountry` vazios; `transactionsLastHour < 0` | 400  | RN-03..RN-06 |

_As decisões de negócio (`APPROVED`, `REVIEW`, `DENIED`) NÃO são erros HTTP: retornam `200`._

## 6. Fora de escopo

- Persistência da transação ou da decisão (stateless; o contador da última hora vem na entrada).
- Cálculo da velocidade (o chamador fornece `transactionsLastHour` já apurado).
- Manutenção das blacklists de comerciante e do estado de bloqueio do cartão (fornecidos na entrada).
- Score de fraude probabilístico / modelo de ML (a triagem é determinística por regras).
- Conversão de moeda (sempre BRL).
- Autenticação / multi-tenant.

## 7. Rastreabilidade

- **Implementação:** `internal/features/fraud_screening/handler.go`, `internal/features/fraud_screening/http.go` (wiring em `main.go`)
- **Testes:** `internal/features/fraud_screening/handler_test.go`, `internal/features/fraud_screening/http_test.go`
- **Doc:** [docs/fraud-screening.md](../../docs/fraud-screening.md)
- **Cobertura de regras:** RN-01 ✓ · RN-02 ✓ · RN-03 ✓ · RN-04 ✓ · RN-05 ✓ · RN-06 ✓ · RN-07 ✓
