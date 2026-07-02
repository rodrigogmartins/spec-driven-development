---
name: implement-spec
description: Implementa uma feature a partir de uma spec aprovada (specs/features/*.spec.md), gerando codigo, testes e doc no padrao creditcard-core, com rastreabilidade das regras RN-xx. Orquestra as skills generate-or-update-endpoint, generate-unit-tests e generate-doc.
argument-hint: "Caminho da spec aprovada, ex: specs/features/consultar-limite.spec.md"
allowed-tools: Read, Grep, Glob, Write, Edit, Bash, Agent, Skill, TaskCreate, TaskUpdate, TaskGet, TaskList
---

# Implementar a partir da Spec

A spec e a fonte de verdade. Voce deriva codigo + testes + doc dela, mantendo
rastreabilidade. NAO invente regras que nao estao na spec; se algo estiver faltando,
PARE e peca para atualizar a spec primeiro (ou rodar `/create-spec`).

Leia primeiro: [CLAUDE.md](../../../CLAUDE.md).

## Diretrizes de execução (custo/latência)

As Fases 1-3 são **mecânicas** — execução direta da spec, não design. Para gastar menos
tokens e tempo:

- **Não delibere passo a passo.** Reserve raciocínio mais profundo para a Fase 0 (desambiguação); as demais são tradução determinística da spec em código/teste/doc.
- **Agrupe edições** independentes numa só mensagem (menos round-trips).
- **Não releia** arquivos já presentes no contexto; leia apenas os trechos faltantes.
- **Ignore avisos cosméticos de lint de markdown** (alinhamento de tabela / `MD060`). NÃO ajuste pipes de tabela — o projeto já desabilita `MD060` em `.markdownlint.json`. Corrija apenas lint que afete renderização (ex.: tabela realmente quebrada).

## Fase 0 — Carregar e validar a spec

1. Leia a spec em `$ARGUMENTS`. Se nenhum caminho foi dado, liste `specs/features/*.spec.md`
   e pergunte qual implementar.
2. **Gate de status:** se `Status` nao for `approved`, PARE e avise o usuario — so specs
   aprovadas sao implementadas. (Excecao: se o usuario confirmar explicitamente que quer
   prosseguir com uma `draft`.)
3. Leia as entidades de dominio referenciadas (`[[...]]`) em `specs/domain/` e o glossario,
   para usar os nomes corretos da linguagem ubiqua.
4. Extraia: modulo alvo, contrato da API, lista de `RN-xx`, casos de uso e tabela de erros.
   Use TaskCreate para registrar uma tarefa por fase.

## Fase 1 — Implementar o endpoint

Invoque a skill **generate-or-update-endpoint** com um pedido construido a partir da spec:
metodo, rota, entradas/validacoes, regras de negocio e erros de dominio (mapeie a tabela de
erros da spec para os error codes). Ao gerar o codigo de negocio:

- Para cada `RN-xx`, adicione um comentario `// RN-xx: <texto resumido>` na linha/bloco que a
  implementa. Toda `RN-xx` da spec DEVE ter um ponto de implementacao identificavel.
- Use os nomes da linguagem ubiqua (glossario), nao sinonimos.

Build deve passar (`go build ./...`) antes de seguir.

## Fase 2 — Testes (rastreabilidade das regras)

Invoque **generate-unit-tests** e/ou siga a Fase 3 de `generate-or-update-endpoint` para
testes de integracao. Requisito de rastreabilidade:

- Cada caso de uso `CAU-xx` da spec vira um subteste cujo nome cita a regra:
  `t.Run("RN-03: GIVEN ... WHEN ... THEN ...", ...)`.
- Toda `RN-xx` da spec precisa de ao menos um teste. Uma regra sem teste = incompleto: volte
  e cubra antes de prosseguir.

Rode os testes; so avance quando passarem.

## Fase 3 — Documentação (obrigatória)

Invoque **document-feature** com o caminho da spec. Ela gera/atualiza a doc de referencia em
`docs/<dominio>.md`, **agrupando toda a documentacao do mesmo dominio no mesmo arquivo**
(nunca um arquivo solto por funcionalidade) e cobrindo sucesso + cada erro da tabela da spec
com exemplos `curl`.

> No alvo `creditcard-core` (com Postman), use tambem **generate-doc** / a Fase 2 de
> `generate-or-update-endpoint` para a collection. Nenhuma feature vira `implemented` sem a
> doc do dominio atualizada (principio 6).

## Fase 4 — Fechar o loop (rastreabilidade reversa)

Edite a spec, secao **7. Rastreabilidade**:

- preencha Implementacao / Testes / Doc com os caminhos reais dos arquivos gerados;
- marque cada `RN-xx` coberta com ✓;
- se TODAS as regras estao cobertas e build + testes passam, mude `Status` para `implemented`.

## Checklist final

- [ ] Spec estava `approved` (ou prosseguir foi confirmado)
- [ ] Toda `RN-xx` tem ponto de implementacao comentado no codigo
- [ ] Toda `RN-xx` tem ao menos um teste que a cita pelo id
- [ ] Todos os erros da tabela da spec retornam o codigo/HTTP especificado
- [ ] Build passa, testes passam, doc gerada
- [ ] Secao de rastreabilidade da spec preenchida e `Status` atualizado
- [ ] (Opcional) rodar `/code-review` no codigo gerado
