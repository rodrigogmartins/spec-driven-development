# POC — Spec-Driven Development

Este repositório é uma POC de **Spec-Driven Development (SDD)**: as **especificações de
domínio** em [specs/](specs/) são a fonte de verdade, e as **skills** em
[.claude/skills/](.claude/skills/) geram o código a partir delas.

O fluxo nunca é "código primeiro". É sempre:

```text
definição de negócio
   │  /create-spec
   ▼
spec versionada (specs/features/<nome>.spec.md)   ← fonte de verdade
   │  /implement-spec
   ▼
código + testes + doc          ← derivado, rastreável de volta à spec
```

## Princípios (constituição)

1. **A spec vem antes do código.** Nenhuma feature é implementada sem uma spec
   aprovada (`Status: approved`) em [specs/features/](specs/features/).
2. **A spec descreve o QUÊ e o PORQUÊ, nunca o COMO.** Decisões de implementação
   (nomes de pacote, libs, SQL) vivem no código, não na spec.
3. **Rastreabilidade obrigatória.** Toda regra de negócio tem um id (`RN-xx`). Esse
   id aparece como comentário no código que a implementa e no nome do teste que a
   cobre. Um `RN-xx` sem teste é uma feature incompleta.
4. **Divergência = a spec ganha.** Se o código diverge da spec, ou a spec está errada
   (corrija a spec primeiro) ou o código está errado (corrija o código). Os dois nunca
   ficam em desacordo silencioso.
5. **Linguagem ubíqua.** Todo termo de negócio usado em specs e código está definido em
   [specs/domain/glossary.md](specs/domain/glossary.md). Mesmo termo = mesmo nome em todo lugar.
6. **Toda funcionalidade é documentada, agrupada por domínio.** Nenhuma feature vira
   `implemented` sem doc atualizada em [docs/](docs/). A documentação de um mesmo domínio fica
   **junta** — um arquivo (ou pasta) por domínio, atualizado no lugar. Nunca um arquivo solto
   por funcionalidade. Adicionar comportamento a um domínio = editar o doc daquele domínio.

## Stack-alvo (igual ao `creditcard-core`)

As skills geram código no mesmo padrão de produção do `creditcard-core`:

- **Go**, arquitetura **vertical slice** — código organizado por feature, não por camada:
  `internal/features/<modulo>/<endpoint>/`
- Separação **handler de negócio** (`handler.go`: `Query`/`Command`, `Handler`, `Handle`)
  vs **adaptador HTTP** (`http.go`: `HTTPHandler` com Gin)
- **DI** via Uber FX (`fx.go`), rotas em `module.go`
- **Telemetria** em toda operação (spans + logs estruturados via `telemetry.Emitter`)
- **Erros de domínio** tipados (`shared/errors.go` + `contracts/errors.go`)
- Dados sensíveis (PAN, CVV, CPF, tokens) **nunca** em log

O detalhe completo dos padrões está nas skills (ex.:
[.claude/skills/generate-or-update-endpoint/SKILL.md](.claude/skills/generate-or-update-endpoint/SKILL.md)).

## Ciclo de vida de uma spec

| Status        | Significado                                              |
|---------------|----------------------------------------------------------|
| `draft`       | Em escrita/discussão. Não implementar.                   |
| `approved`    | Negócio validou. Liberada para `/implement-spec`.        |
| `implemented` | Código + testes + doc existem e cobrem todas as `RN-xx`. |

Feature `implemented` ainda evolui. **Bug** (defeito reativo) → `/report-bug`: reproduz, tria
(código diverge da spec **ou** spec tem lacuna) e corrige mantendo a spec como fonte de verdade;
o bug vira um arquivo em [specs/bugs/](specs/bugs/) com ciclo `open` → `fixed` e um teste de
regressão que cita `BUG-xx` e a `RN-xx`. **Mudança de regra** (proativa) → edite a `RN-xx` na
spec e rode `/implement-spec` de novo. Nos dois casos o "quê" muda na spec, nunca só no código.

## Operação (custo e latência)

- **Fases mecânicas rodam enxutas.** Implementar a partir de uma spec aprovada (editar
  código/teste/doc) é tradução determinística, não design — não merece raciocínio profundo
  a cada passo. Agrupe edições, não releia o que já está no contexto, e reserve deliberação
  para a desambiguação (Fase 0 do `/implement-spec`).
- **Lint cosmético de markdown não é perseguido.** `MD060` (alinhamento de tabela) e `MD013`
  (comprimento de linha) estão desabilitados em [.markdownlint.json](.markdownlint.json).
  Corrija apenas lint que afete renderização. Não reformate tabelas/linhas por estética.

## Onde fica o quê

- [specs/README.md](specs/README.md) — como escrever specs (formato, EARS, exemplos)
- [specs/_templates/](specs/_templates/) — templates de feature e de domínio
- [specs/domain/](specs/domain/) — entidades, invariantes e glossário (linguagem ubíqua)
- [specs/features/](specs/features/) — uma spec por feature/caso de uso
- [specs/bugs/](specs/bugs/) — defeitos triados e rastreáveis (`BUG-xx`)
- [docs/](docs/) — documentação de referência, **um arquivo/pasta por domínio**
- [.claude/skills/](.claude/skills/) — skills que geram código e doc a partir das specs
- [RUNBOOK.md](RUNBOOK.md) — roteiro de demonstração da POC (apresentação)
