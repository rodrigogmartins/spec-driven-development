# Bug: <título curto do defeito>

> **Bug ID:** BUG-<nnn>
> **Status:** open  <!-- open | fixed -->
> **Reportado em:** <AAAA-MM-DD>
> **Domínio / módulo:** `internal/features/<modulo>`
> **Spec relacionada:** SPEC-<modulo>-<nnn> (regra afetada: `RN-xx`)
> **Severidade:** low | medium | high

## 1. Comportamento observado

_O que aconteceu, do ponto de vista de quem reportou. Entrada, saída errada, contexto._
_Nunca inclua dados sensíveis (PAN, CVV, CPF, tokens)._

## 2. Comportamento esperado

_O que deveria acontecer — segundo a spec, ou segundo o negócio se a spec for omissa._

## 3. Reprodução

```bash
curl -s localhost:8080/api/v1/... -H 'Content-Type: application/json' \
  -d '{ ... }'
# → resposta observada (a errada)
```

## 4. Triagem (preencher na análise)

Marque **UMA** classificação. Constituição, princípio 4: **a spec ganha** — os dois nunca
ficam em desacordo silencioso.

- [ ] **A — Código diverge da spec.** A spec está correta; o código não a cumpre.
      → Corrigir o **código** + teste de regressão citando `BUG-xx`. **A spec NÃO muda.**
- [ ] **B — Lacuna / erro na spec.** A spec está omissa, ambígua ou errada.
      → Corrigir a **spec primeiro** (nova/ajustada `RN-xx`), depois re-implementar
      (`/implement-spec`) e cobrir com teste. Atualizar glossário/doc se necessário.

**Regra afetada:** `RN-xx` (ou "nova regra necessária: RN-yy")
**Análise:** _por que é A ou B — a evidência que decidiu a classificação._

## 5. Correção

| Item                | Valor |
|---------------------|-------|
| Mudança na spec     | _link/RN alterada, ou "nenhuma (tipo A)"_ |
| Mudança no código   | _arquivos_ |
| Teste de regressão  | _nome do teste — DEVE citar `BUG-xx` e a `RN-xx`_ |
| Doc atualizada      | `docs/<dominio>.md` (se o comportamento visível mudou) |

## 6. Rastreabilidade (preenchido ao fechar — Status: fixed)

- **Fix:** `internal/features/<modulo>/...`
- **Teste de regressão:** `t.Run("BUG-xx / RN-xx: GIVEN ... WHEN ... THEN ...", ...)`
- **Doc:** [docs/<dominio>.md](../../docs/<dominio>.md)
