# Curls prontos para a demo

Copiar e colar direto no terminal. A API sobe com `go run .` e ouve em `:8080`.
Cada bloco traz, comentada, a resposta esperada.

> Dica: para ver o JSON formatado, acrescente ` | jq` no fim (se tiver `jq` instalado).

---

## 0. Subir a API

```bash
go run .
# → credit-analysis API ouvindo em :8080   (deixe rodando numa aba separada)
```

---

## 1. Versão inicial do sistema

Um cenário **feliz** e um **triste** por domínio — para mostrar o que a POC já faz hoje.

### Cashback  (`docs/cashback.md`)

```bash
# FELIZ — supermercado + cliente black → 3% × 2 = 6%
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' -d '{"purchaseAmount":100,"category":"supermercado","tier":"black"}' | jq
# → {"cashbackAmount":6,"effectiveRate":0.06,"reasons":["supermercado 3% × black 2x = 6% (R$ 6.00)"]}
```

```bash
# TRISTE — categoria fora do enum → 400 INVALID_REQUEST
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' -d '{"purchaseAmount":100,"category":"joalheria","tier":"black"}' | jq
# → {"error":{"code":"INVALID_REQUEST","message":"category inválida: use supermercado, combustivel, restaurante, farmacia ou outros"}}
```

### Análise de crédito  (`docs/credit-analysis.md`)

```bash
# FELIZ — aprovado, limite base 2x
curl -s localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' -d '{"age":30,"monthlyIncome":5000,"creditScore":720,"monthlyDebts":1000,"hasNegativeRecord":false,"requestedLimit":15000}' | jq
# → {"decision":"APPROVED","approvedLimit":10000,"reasons":["score 720 → fator 2x (limite base R$ 10000.00)"]}
```

```bash
# TRISTE — negado por múltiplos motivos (resultado de negócio, ainda 200)
curl -s localhost:8080/api/v1/credit-analysis -H 'Content-Type: application/json' -d '{"age":17,"monthlyIncome":500,"creditScore":400,"monthlyDebts":0,"hasNegativeRecord":true,"requestedLimit":5000}' | jq
# → {"decision":"DENIED","approvedLimit":0,"reasons":["UNDERAGE...","INSUFFICIENT_INCOME...","NEGATIVE_RECORD...","LOW_SCORE..."]}
```

### Triagem antifraude  (`docs/fraud-screening.md`)

```bash
# FELIZ — sem sinais de risco → aprovado
curl -s localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' -d '{"amount":500,"transactionCountry":"BR","customerCountry":"BR","transactionsLastHour":1,"cardBlocked":false,"merchantBlacklisted":false}' | jq
# → {"decision":"APPROVED","reasons":[]}
```

```bash
# TRISTE — vários sinais → recusado (decisão mais severa vence)
curl -s localhost:8080/api/v1/fraud-screening -H 'Content-Type: application/json' -d '{"amount":60000,"transactionCountry":"US","customerCountry":"BR","transactionsLastHour":10,"cardBlocked":false,"merchantBlacklisted":false}' | jq
# → {"decision":"DENIED","reasons":["AMOUNT_TOO_HIGH...","COUNTRY_MISMATCH...","VELOCITY..."]}
```

### Parcelamento de fatura  (`docs/installment.md`)

```bash
# FELIZ — R$ 1000 em 3x a 1,99% a.m. (tabela Price)
curl -s localhost:8080/api/v1/installment-simulation -H 'Content-Type: application/json' -d '{"statementAmount":1000,"installments":3}' | jq
# → {"eligible":true,"installmentValue":346.69,"totalWithInterest":1040.07,"monthlyRate":0.0199,...}
```

```bash
# TRISTE — parcela abaixo de R$ 50 → opção inelegível (resultado de negócio, 200)
curl -s localhost:8080/api/v1/installment-simulation -H 'Content-Type: application/json' -d '{"statementAmount":100,"installments":3}' | jq
# → {"eligible":false,"installmentValue":34.67,...,"reasons":["parcela de R$ 34.67 abaixo do mínimo de R$ 50.00 para 3x"]}
```

---

## 2. Feature em foco: ajuste no cashback (supermercado 3% → 4%)

O ajuste: elevar o percentual base de **supermercado** de 3% para 4% na `RN-02` da spec, e
re-derivar com `/implement-spec`. Use os curls abaixo **antes** e **depois** do ajuste.

### Cenário FELIZ 

```bash
# MESMO request, rodado ANTES e DEPOIS do ajuste
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' -d '{"purchaseAmount":100,"category":"supermercado","tier":"black"}' | jq
# ANTES  → {"cashbackAmount":6,"effectiveRate":0.06,"reasons":["supermercado 3% × black 2x = 6% (R$ 6.00)"]}
# DEPOIS → {"cashbackAmount":8,"effectiveRate":0.08,"reasons":["supermercado 4% × black 2x = 8% (R$ 8.00)"]}
```

### Cenário TRISTE — o que NÃO deve mudar (a validação continua firme)

```bash
# categoria fora do enum → 400 INVALID_REQUEST, igual antes e depois
curl -s -i localhost:8080/api/v1/cashback -H 'Content-Type: application/json' -d '{"purchaseAmount":100,"category":"joalheria","tier":"black"}' | head -1
# ANTES e DEPOIS → HTTP/1.1 400 Bad Request
```

```bash
# outra categoria (combustivel) NÃO muda — o ajuste foi só em supermercado
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' -d '{"purchaseAmount":100,"category":"combustivel","tier":"gold"}'
# ANTES e DEPOIS → {"cashbackAmount":3,"effectiveRate":0.03,...}   (2% × 1,5 = 3%, intacto)
```

> **Como aplicar o ajuste ao vivo:** edite a tabela da `RN-02` em
>
> [specs/features/calculo-cashback.spec.md](specs/features/calculo-cashback.spec.md)
> (`supermercado 3% → 4%`), rode `/implement-spec specs/features/calculo-cashback.spec.md` e
> reinicie a API (`Ctrl+C` na aba do servidor + `go run .`). Depois rode de novo o curl FELIZ.
