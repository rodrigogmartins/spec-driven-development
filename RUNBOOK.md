# Runbook da apresentação — Spec-Driven Development

Roteiro fechado para demonstrar a POC ao vivo. Quatro cenários, na ordem sugerida. Cada um
tem: **fala de abertura**, **passo a passo copiável**, **resultado esperado** e **como
restaurar** o repositório depois.

> A ideia central a repetir em toda demo: **a spec é a fonte de verdade; o código é derivado.**
> Nunca editamos o "quê" no código — editamos na spec e re-derivamos.

## Arco da apresentação

| # | Cenário | Mostra | Domínio | Toca código? |
|---|---------|--------|---------|--------------|
| 1 | Criar uma spec nova | `/create-spec` → aprovar → `/implement-spec` | **novo**: parcelamento | sim (gerado) |
| 2 | Editar uma spec existente | iterar no markdown **antes** do código | parcelamento (draft) | não |
| 3 | Lidar com um bug | `/report-bug` → triar (spec vs código) → corrigir | cashback | sim |
| 4 | Alterar uma regra já implementada | editar `RN-xx` → `/implement-spec` re-deriva | cashback | sim |

Arco narrativo: **1→2** nasce um domínio novo (barato, tudo em markdown até aprovar);
**3→4** evoluímos um domínio já em produção de duas formas — um **defeito** (reativo) e uma
**mudança de negócio planejada** (proativa).

---

## Preparação (antes de subir ao palco)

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

**Fala de abertura:**
> "Vamos criar uma funcionalidade nova: simular o parcelamento de uma fatura. Repare que eu
> não vou escrever código — vou descrever o negócio, e a spec vira o contrato."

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

**Objetivo:** mostrar que **mudar de ideia é barato** enquanto está na spec. Refinar uma regra
antes de aprovar é editar markdown — zero retrabalho de código.

**Fala de abertura:**
> "O negócio reviu e pediu um ajuste antes de aprovar. Como ainda estamos na spec, isso é só
> editar texto — nenhum código foi gerado ainda."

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

**Fala de abertura:**
> "Chegou um relato de produção: um cliente mandou uma categoria válida e tomou erro. Sob SDD,
> a primeira coisa não é abrir o código — é perguntar se a spec sequer previu esse caso."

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

**Fala de fechamento:**
> "O 'bug' não estava no código — estava na spec incompleta. Consertar só o código teria
> deixado a próxima pessoa cair no mesmo buraco. Agora a regra é explícita e tem teste."

**Restaurar:** `git checkout . && git clean -fd` **ou**, sem git: apague
`specs/bugs/BUG-001-*.spec.md`, reverta a `RN-06` na spec de cashback, e desfaça a
normalização + o teste em `internal/features/cashback/`.

---

## Demo 4 — Alterar uma regra de negócio já implementada

**Objetivo:** mostrar a evolução **planejada** (não um defeito) de algo em produção. O negócio
muda um parâmetro; a spec é o ponto de entrada; código, testes e doc são re-derivados.

**Fala de abertura:**
> "Agora não é um bug — é o negócio decidindo mudar uma regra: o teto mensal de cashback sobe
> de R$ 100 para R$ 150. Onde eu mexo primeiro? Na spec, sempre."

### Passo 1 — Alterar a regra na spec

```text
Na spec specs/features/calculo-cashback.spec.md, a RN-05 muda: o teto mensal de cashback passa
de R$ 100,00 para R$ 150,00. Atualize a regra, os casos de uso (CAU-07, CAU-08) e o glossário
(termo "Teto mensal de cashback"). Depois re-implemente a partir da spec.
```

Ou, explicitamente pela skill, após editar a `RN-05`:

```text
/implement-spec specs/features/calculo-cashback.spec.md
```

### Passo 2 — Ver o efeito em cadeia

A partir da spec alterada, a re-implementação ajusta:

- o parâmetro no código (`monthlyCashbackCap` em
  [cashback/handler.go](internal/features/cashback/handler.go));
- os testes cujos valores esperados dependiam do teto (os `CAU` de teto mensal);
- a doc do domínio ([docs/cashback.md](docs/cashback.md)) e o glossário.

```bash
go test ./internal/features/cashback/...
curl -s localhost:8080/api/v1/cashback -H 'Content-Type: application/json' \
  -d '{"purchaseAmount":1000,"category":"supermercado","tier":"gold","accumulatedCashback":140}'
# → cashbackAmount 10  (restavam R$ 10 até o novo teto de R$ 150)
```

**Fala de fechamento:**
> "Uma mudança de número de negócio entrou por um lugar só — a spec — e propagou de forma
> rastreável para código, teste e doc. Sem caça a constantes espalhadas."

> **Variante mais rica (se sobrar tempo):** adicionar um tier novo `platinum` (2,5×) à `RN-03`.
> Toca enum, mapa de multiplicadores, validação, glossário, doc e testes — mostra o alcance da
> rastreabilidade num escopo maior.

**Restaurar:** `git checkout . && git clean -fd` **ou**, sem git: reverta a `RN-05` (e o
glossário) na spec, `monthlyCashbackCap` em `handler.go`, e os testes/doc alterados.

---

## Colinha de tempos

| Demo | Duração alvo | Depende de |
|------|--------------|------------|
| 1 — criar spec | 4–6 min | — |
| 2 — editar spec | 2–3 min | Demo 1 |
| 3 — bug | 4–5 min | API rodando |
| 4 — alterar regra | 3–4 min | API rodando |

## Se algo der errado ao vivo

- **Skill não aparece / nome errado:** digite `/` e confira a lista; nomes são
  `create-spec`, `implement-spec`, `report-bug`.
- **`go run .` na porta ocupada:** `lsof -ti:8080 | xargs kill` e suba de novo.
- **Geração divergiu do roteiro:** é esperado — a IA não é determinística. Foque na
  *mecânica* (spec → derivação → rastreabilidade), não em bater valores exatos.
- **Reset rápido:** `git checkout . && git clean -fd` (se rodou o `git init` da preparação).
