
```bash
go run .
# → credit-analysis API ouvindo em :8080   (deixe rodando numa aba separada)
```

---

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

---

## ajuste no cashback (supermercado 3% → 4%)

O ajuste: elevar o percentual base de **supermercado** de 3% para 4% na `RN-02` da spec, e
re-derivar com `/implement-spec`. Use os curls abaixo **antes** e **depois** do ajuste.

/implement-spec specs/features/calculo-cashback.spec.md

---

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

--- 

### Passo 1 — Gerar a spec

Cole no Claude Code:

```text
/create-spec Simulação de parcelamento de fatura. Dado o valor total de uma fatura e o
número de parcelas desejado, calcular o valor de cada parcela e o total com juros.
À vista (1x) não tem juros. De 2x a 6x, juros de 1,99% ao mês; de 7x a 12x, 2,99% ao mês,
compostos (tabela Price). Máximo de 12 parcelas. Valor mínimo de parcela R$ 50,00 — se o
parcelamento pedido resultar em parcela abaixo disso, a opção é inelegível (resultado de
negócio, não erro HTTP). Stateless, sem persistência. Módulo alvo internal/features/installment.
```

### Implementar

```text
/implement-spec specs/features/parcelamento-fatura.spec.md
```

##  Lidar com um bug

```bash
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"Supermercado","tier":"black"}' | jq
# → HTTP 400  {"error":{"code":"INVALID_REQUEST","message":"category inválida..."}}
```

### reportar e triar

```text
/report-bug No cálculo de cashback, enviar category "Supermercado" (com inicial maiúscula)
retorna 400 INVALID_REQUEST, mas o usuário considera uma categoria válida. Esperado: aceitar
a categoria independentemente de maiúsculas/minúsculas.
```

## Demo 4 — Alterar uma regra de negócio já implementada

### Passo 0 — Mostrar a versão inicial (antes)

```bash
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"supermercado","tier":"black"}'
# → cashbackAmount 6  (supermercado 3% × black 2x = 6%)
```

### Passo 1 — Alterar a regra na spec

O negócio decidiu: **supermercado passa de 3% para 4%**.

```text
Na spec specs/features/calculo-cashback.spec.md, a RN-02 muda: o percentual base de
supermercado passa de 3% para 4%. Atualize a regra, a tabela de percentual efetivo (RN-05) e
os casos de uso afetados. Depois re-implemente a partir da spec.
```

Depois de editar a `RN-02`, rode a skill:

```text
/implement-spec specs/features/calculo-cashback.spec.md
```

```bash
# FELIZ (depois): o número muda na frente da plateia
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"supermercado","tier":"black"}' | jq
# → cashbackAmount 8  (supermercado 4% × black 2x = 8%)

# TRISTE (não muda): validação de contrato segue firme
curl -s -i localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"joalheria","tier":"black"}' | head -1
# → HTTP/1.1 400 Bad Request
```