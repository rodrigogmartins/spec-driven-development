# Bugs (`specs/bugs/`)

Um **bug** é uma divergência entre o que o sistema faz e o que deveria fazer. Nesta POC,
"deveria" tem uma fonte de verdade: a **spec**. Por isso todo bug começa por uma pergunta de
triagem — e é isso que esta pasta agrupa: os bugs encontrados, já classificados e rastreáveis
de volta à regra que tocaram.

Cada bug vira um arquivo `specs/bugs/BUG-<nnn>-<slug>.spec.md`, criado a partir de
[../_templates/bug.spec.md](../_templates/bug.spec.md).

## A pergunta de triagem: quem está errado?

Constituição, **princípio 4** — _divergência = a spec ganha_. Um bug nunca deixa spec e código
em desacordo silencioso. Ele cai em um de dois tipos:

| Tipo | O que significa | Como se corrige |
|------|-----------------|-----------------|
| **A — Código diverge da spec** | A regra na spec está certa; o código não a cumpre. | Corrige o **código** + **teste de regressão** citando `BUG-xx`. A spec **não muda**. |
| **B — Lacuna / erro na spec** | A spec está omissa, ambígua ou errada — o código faz "algo", mas o negócio nunca foi especificado. | Corrige a **spec primeiro** (nova/ajustada `RN-xx`), depois re-implementa e cobre com teste. |

O tipo B é o mais revelador: o "bug" não estava no código, estava na **ausência de
especificação**. Corrigir o código sem corrigir a spec só esconde o problema até a próxima vez.

## Fluxo

1. **Registrar + triar** — `/report-bug "<o que aconteceu>"`. A skill reproduz, lê a spec e o
   código do domínio, **classifica (A ou B)** e cria o arquivo do bug com `Status: open`.
2. **Corrigir** — conforme o tipo:
   - **A:** conserta o código, adiciona teste de regressão que cita `BUG-xx` e a `RN-xx`.
   - **B:** ajusta a spec (a `RN-xx`), roda `/implement-spec` para re-derivar código + teste + doc.
3. **Fechar** — preenche a rastreabilidade do bug e muda `Status` para `fixed`. Se o
   comportamento visível mudou, a doc do domínio (`docs/<dominio>.md`) é atualizada.

## Rastreabilidade

O teste de regressão cita o bug **e** a regra: `t.Run("BUG-07 / RN-02: ...")`. Assim, meses
depois, qualquer um consegue partir do bug e chegar ao teste que garante que ele não volta —
e à regra de negócio que estava em jogo.

## Ciclo de vida

| Status  | Significado                                                        |
|---------|--------------------------------------------------------------------|
| `open`  | Reportado e triado. Aguardando (ou em) correção.                   |
| `fixed` | Código + teste de regressão existem; spec/doc atualizadas se preciso. |
