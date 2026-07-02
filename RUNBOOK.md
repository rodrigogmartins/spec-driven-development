# Runbook da apresentação — Spec-Driven Development


## Arco da apresentação

| # | Cenário | Mostra | Domínio | Toca código? |
|---|---------|--------|---------|--------------|
| 1 | Criar uma spec nova | `/create-spec` → aprovar → `/implement-spec` | **novo**: parcelamento | sim (gerado) |
| 2 | Editar uma spec existente | iterar no markdown **antes** do código | parcelamento (draft) | não |
| 3 | Lidar com um bug | `/report-bug` → triar (spec vs código) → corrigir | cashback | sim |
| 4 | Alterar uma regra já implementada | editar `RN-xx` → `/implement-spec` re-deriva | cashback | sim |

---

## Preparação

```bash
cd /Users/maxter/repos/poc-spec-dd

# 1. Tudo compila e passa (estado limpo)
go build ./...
go test ./...

# 2. (RECOMENDADO) versione para reset trivial entre ensaios — o repo NÃO é git ainda
git init -q && git add -A && git commit -q -m "baseline da POC"
```

**Subir a API** (deixe rodando numa aba separada — usada nos Demos 3 e 4):

```bash
go run .        # ouve em :8080
```

**Reset entre ensaios:**

- Com git (recomendado): `git checkout . && git clean -fd` volta ao baseline.
- Sem git: cada demo abaixo lista em **"Restaurar"** exatamente os arquivos criados/alterados.

**Dica de tela:** deixe abertos lado a lado o `specs/` (fonte de verdade) e o `internal/features/`
(derivado). O impacto visual é ver a spec mudar e o código acompanhar.

---

## Demo 1 — Criar uma spec nova

**Objetivo:** mostrar que uma funcionalidade nasce como **spec**, não como código. A IA
entrevista, escreve a spec em EARS, e só depois gera código + testes + doc rastreáveis.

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

### Passo 2 — Responder a entrevista (crib sheet)

A skill vai perguntar só o que não deu para inferir. Respostas prontas:

| Se perguntar… | Responda |
|---------------|----------|
| Juros simples ou compostos? | Compostos (tabela Price). |
| Inelegível = erro 400 ou resultado 200? | **200** com `eligible: false` e o motivo — igual ao padrão da POC (resultado de negócio ≠ erro HTTP). |
| Parcelas fora de 1–12? | `400 INVALID_REQUEST` (fora do contrato). |
| Auth / multi-tenant? | Nenhuma (POC). |
| Moeda? | Sempre BRL. |

**Resultado esperado:** arquivo `specs/features/parcelamento-fatura.spec.md`, `Status: draft`,
com ~5 regras:

- **RN-01** parcelas entre 1 e 12
- **RN-02** 1x sem juros
- **RN-03** taxa por faixa (2–6x = 1,99%; 7–12x = 2,99%)
- **RN-04** cálculo Price, arredondado a 2 casas
- **RN-05** parcela mínima R$ 50,00 → opção inelegível

> **Ponto a martelar:** até aqui **não existe uma linha de Go**. A discussão de negócio
> aconteceu inteira no markdown — barata de mudar.

### Passo 3 — Aprovar e implementar

Mude o cabeçalho da spec para `Status: approved` (uma linha — pode editar na mão ao vivo).
Depois:

```text
/implement-spec specs/features/parcelamento-fatura.spec.md
```

A skill gera `internal/features/installment/` (handler + http), testes cujos nomes citam cada
`RN-xx`, e a doc do domínio em `docs/`. Ao final, atualiza a spec para `Status: implemented`.

```bash
go test ./internal/features/installment/...
```

**Fala de fechamento:**
> "Um comando: código, testes e documentação — e cada regra de negócio rastreável até o teste
> que a cobre."

**Restaurar:** `git checkout . && git clean -fd` **ou**, sem git, apague:
`specs/features/parcelamento-fatura.spec.md`, `internal/features/installment/`, a seção de
parcelamento em `docs/`, e o wiring adicionado em `main.go`.

---

## Demo 2 — Editar uma spec existente

> **Pré-requisito:** rode o Demo 1 primeiro (usamos a spec de parcelamento). Se for
> apresentar isolado, gere antes um draft com o Passo 1 do Demo 1.
>
> **Onde encaixa:** este demo vive **entre criar e aprovar** o Demo 1 — ou seja, edite o
> `draft` (Passo 1 do Demo 1) → **refine aqui** → só então aprove e rode `/implement-spec`.
> Enquanto é `draft`, mudar de ideia é só markdown.

**Objetivo:** mostrar que **mudar de ideia é barato** enquanto está na spec. Refinar uma regra
antes de aprovar é editar markdown — zero retrabalho de código.

### Passo 1 — Refinar uma regra

Peça ao Claude Code (ou edite a spec direto):

```text
Na spec specs/features/parcelamento-fatura.spec.md, ajuste a RN-05: o valor mínimo de parcela
passa de R$ 50,00 para R$ 100,00. Atualize também os casos de uso e a tabela de erros que
mencionam esse valor, e mantenha a rastreabilidade coerente. Não gere código ainda.
```

**Resultado esperado:** a `RN-05` e os `CAU-xx` afetados passam a citar R$ 100,00. A spec
continua `draft`/`approved` — **nenhum arquivo em `internal/` mudou**.

> **Ponto a martelar:** o diff está inteiro em `specs/`. Comparar o custo disto com "descobrir
> na revisão de PR que o número estava errado no código e nos testes".

### Passo 2 (opcional) — Só então implementar

Se quiser encadear com o Demo 1: aprove e rode `/implement-spec` novamente — o código nasce já
com R$ 100,00.

**Restaurar:** reverta a edição na spec (`git checkout specs/` ou desfaça a linha da `RN-05`).

---

## Demo 3 — Lidar com um bug

**Objetivo:** mostrar como um defeito é tratado sob SDD. A pergunta não é "onde está o bug no
código?", e sim **"quem está errado, o código ou a spec?"** (princípio 4: _a spec ganha_).

### Passo 1 — Ver o bug ao vivo (API precisa estar rodando)

```bash
curl -s -i localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"Supermercado","tier":"black"}'
# → HTTP 400  {"error":{"code":"INVALID_REQUEST","message":"category inválida..."}}
```

`"Supermercado"` (com maiúscula) é rejeitada — a validação faz match exato com o enum em
minúsculas ([cashback/http.go:51](internal/features/cashback/http.go#L51)).

### Passo 2 — Reportar e triar

```text
/report-bug No cálculo de cashback, enviar category "Supermercado" (com inicial maiúscula)
retorna 400 INVALID_REQUEST, mas o usuário considera uma categoria válida. Esperado: aceitar
a categoria independentemente de maiúsculas/minúsculas.
```

A skill reproduz, lê a spec e o código, e **tria**. Conduza a conclusão:

> A spec `calculo-cashback` define o enum em minúsculas e **é omissa** sobre caixa. Não é o
> código violando uma regra existente — é uma **lacuna na spec (tipo B)**. O negócio decide:
> "categoria deve ser case-insensitive". Então **corrigimos a spec primeiro** (nova regra),
> e só então o código.

**Resultado esperado:** arquivo `specs/bugs/BUG-001-cashback-categoria-case-sensitive.spec.md`
(`Status: open`), classificado **tipo B**, apontando a `RN-02` afetada.

### Passo 3 — Corrigir (spec → código → teste)

A skill, por ser tipo B: adiciona uma regra à spec (ex.: `RN-06` — normalizar `category` para
minúsculas antes de validar), normaliza no código
([cashback/http.go](internal/features/cashback/http.go)) e cria um **teste de regressão** cujo
nome cita o bug e a regra:

```go
t.Run("BUG-001 / RN-06: GIVEN category em maiúscula WHEN calcula THEN normaliza e aceita", ...)
```

```bash
go test ./internal/features/cashback/...
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"Supermercado","tier":"black"}'
# → 200  cashbackAmount 6  (agora aceita)
```

Ao fim, `Status: fixed` no arquivo do bug, com rastreabilidade preenchida.

**Restaurar:** `git checkout . && git clean -fd` **ou**, sem git: apague
`specs/bugs/BUG-001-*.spec.md`, reverta a `RN-06` na spec de cashback, e desfaça a
normalização + o teste em `internal/features/cashback/`.

---

## Demo 4 — Alterar uma regra de negócio já implementada

**Objetivo:** mostrar a evolução **planejada** (não um defeito) de algo em produção. O negócio
muda um parâmetro; a spec é o ponto de entrada; código, testes e doc são re-derivados.

> Curls de apoio (antes/depois, feliz/triste) prontos em [DEMO-CURLS.md](DEMO-CURLS.md), seção 2.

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

### Passo 2 — Ver o efeito em cadeia

A partir da spec alterada, a re-implementação ajusta:

- o parâmetro no código (`categoryRates["supermercado"]` em
  [cashback/handler.go](internal/features/cashback/handler.go));
- o teste cujo valor esperado dependia da taxa (o `CAU` de supermercado);
- a doc do domínio ([docs/cashback.md](docs/cashback.md)).

Reinicie a API (`Ctrl+C` no servidor + `go run .`) e rode o **mesmo** request:

```bash
go test ./internal/features/cashback/...
# FELIZ (depois): o número muda na frente da plateia
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"supermercado","tier":"black"}'
# → cashbackAmount 8  (supermercado 4% × black 2x = 8%)

# TRISTE (não muda): validação de contrato segue firme
curl -s -i localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":100,"category":"joalheria","tier":"black"}' | head -1
# → HTTP/1.1 400 Bad Request
```

> **Ensaiado e validado:** o mesmo request sai de `R$ 6` para `R$ 8`; `combustivel` e as demais
> categorias não mudam; a validação de categoria inválida continua retornando 400.

**Restaurar (voltar ao 3% para reapresentar):**

```bash
git checkout 02bee18 -- internal/features/cashback specs/features/calculo-cashback.spec.md docs/cashback.md
```

Isso reverte só o cashback ao estado inicial, preservando as demais features. (Ou
`git checkout . && git clean -fd` para voltar tudo ao baseline.)
