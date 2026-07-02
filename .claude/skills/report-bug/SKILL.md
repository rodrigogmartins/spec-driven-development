---
name: report-bug
description: Registra e tria um bug numa feature ja implementada, classificando-o como "codigo diverge da spec" (corrige codigo + teste de regressao) ou "lacuna na spec" (corrige a spec primeiro, depois re-implementa). Cria o arquivo em specs/bugs/ com rastreabilidade BUG-xx / RN-xx.
argument-hint: "Descreva o comportamento errado observado (entrada, saida errada, dominio)"
allowed-tools: Read, Grep, Glob, Write, Edit, Bash, Skill, AskUserQuestion
---

# Reportar e Triar um Bug

Um bug e uma divergencia entre o que o sistema faz e o que a spec diz que ele deveria fazer.
Voce reproduz, **classifica** e corrige mantendo a spec como fonte de verdade.

Leia primeiro: [CLAUDE.md](../../../CLAUDE.md) e [specs/bugs/README.md](../../../specs/bugs/README.md).

## Fase 0 — Entender e reproduzir

1. Leia `$ARGUMENTS`: qual dominio, qual entrada, qual saida errada. Se algo essencial para
   reproduzir estiver faltando (entrada exata, o que era esperado), pergunte com
   **AskUserQuestion** — apenas o que impede a reproducao.
2. Identifique o dominio/modulo afetado e leia:
   - a **spec** da feature (`specs/features/<nome>.spec.md`) — em especial as `RN-xx` e a
     tabela de erros;
   - o **codigo** que a implementa (`internal/features/<modulo>/`).
3. Reproduza o comportamento (rode os testes existentes ou construa a chamada). Confirme que o
   defeito e real antes de prosseguir. Nunca use dados sensiveis reais na reproducao.

## Fase 1 — Triar (a decisao que importa)

Classifique em **A** ou **B**. Esta e a fase que merece raciocinio; as demais sao mecanicas.

- **A — Codigo diverge da spec.** Existe uma `RN-xx` que descreve o comportamento correto e o
  codigo nao a cumpre. A spec esta certa.
- **B — Lacuna / erro na spec.** Nao ha `RN-xx` que cubra o caso (spec omissa/ambigua), ou a
  `RN-xx` existente esta errada para o negocio. O codigo faz "algo" nao especificado.

Se a fronteira A/B depender de uma decisao de negocio ("categorias deveriam ser
case-insensitive?"), **pergunte** — a resposta define a classificacao e a correcao.

## Fase 2 — Registrar o bug

Crie `specs/bugs/BUG-<nnn>-<slug>.spec.md` a partir de
[bug.spec.md](../../../specs/_templates/bug.spec.md) (numero sequencial). Preencha secoes 1-4:
observado, esperado, reproducao e a triagem (marque A ou B, aponte a `RN-xx` afetada e a
evidencia). `Status: open`.

## Fase 3 — Corrigir

**Se tipo A (codigo diverge):**
1. Corrija o codigo. Mantenha o comentario `// RN-xx` no ponto corrigido.
2. Adicione um **teste de regressao** cujo nome cita o bug e a regra:
   `t.Run("BUG-xx / RN-yy: GIVEN ... WHEN ... THEN ...", ...)`. Ele deve falhar sem a correcao.
3. Rode `go test ./...`. A spec **nao muda**.

**Se tipo B (lacuna na spec):**
1. Corrija a **spec primeiro**: ajuste/adicione a `RN-xx`, atualize casos de uso e tabela de
   erros. Se introduzir termo novo, adicione ao glossario. (Nao escreva codigo antes disto.)
2. Re-derive o codigo a partir da spec corrigida — invoque **implement-spec** (ou
   **generate-or-update-endpoint** para a mudanca pontual). Garanta o comentario `// RN-xx`.
3. Adicione o teste de regressao citando `BUG-xx` e a nova/ajustada `RN-xx`. Rode os testes.

## Fase 4 — Fechar o loop

1. Preencha as secoes 5-6 do arquivo do bug (o que mudou, arquivos, nome do teste) e mude
   `Status` para `fixed`.
2. Se o comportamento visivel mudou, atualize a doc do dominio (`docs/<dominio>.md`) —
   invoque **document-feature** se necessario.
3. Se a spec mudou (tipo B), atualize a secao de rastreabilidade dela.

## Checklist

- [ ] Bug reproduzido antes de corrigir
- [ ] Classificado A ou B, com a `RN-xx` afetada apontada
- [ ] Arquivo criado em `specs/bugs/` a partir do template
- [ ] (Tipo B) spec corrigida ANTES do codigo
- [ ] Teste de regressao cita `BUG-xx` e `RN-xx` e passa
- [ ] `go test ./...` verde
- [ ] Doc do dominio atualizada se o comportamento visivel mudou
- [ ] `Status: fixed` e rastreabilidade preenchida
