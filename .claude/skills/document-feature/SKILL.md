---
name: document-feature
description: Gera ou atualiza a documentacao de referencia de uma funcionalidade, agrupando toda a documentacao de um mesmo dominio no mesmo arquivo (docs/<dominio>.md). Deriva da spec + codigo. Nunca cria um arquivo solto por funcionalidade.
argument-hint: "Caminho da spec OU nome do dominio/funcionalidade a documentar"
allowed-tools: Read, Grep, Glob, Write, Edit
---

# Documentar Funcionalidade

Toda funcionalidade DEVE estar documentada. A regra de ouro:
**documentacao do mesmo dominio fica junta** — um arquivo por dominio (`docs/<dominio>.md`),
atualizado no lugar. Nunca crie um arquivo solto por funcionalidade.

Leia primeiro: [CLAUDE.md](../../../CLAUDE.md) (principio 6) e
[docs/README.md](../../../docs/README.md).

> **Custo:** ignore avisos cosméticos de lint markdown (`MD060` alinhamento de tabela, `MD013`
> comprimento de linha — já desabilitados em `.markdownlint.json`). Não reformate tabelas por
> estética; mescle o conteúdo e siga.

## Fase 0 — Identificar o domínio

1. Leia `$ARGUMENTS`. Pode ser o caminho de uma spec (`specs/features/*.spec.md`) ou o nome
   de um dominio/funcionalidade. A partir dele, determine o **dominio** (ex.: a feature
   "consultar limite" pertence ao dominio `credit-analysis`).
2. Leia a spec de origem (regras `RN-xx`, contrato da API, erros, exemplos) e, se existir, o
   codigo implementado, para documentar o comportamento real.
3. Verifique se ja existe `docs/<dominio>.md` (ou pasta `docs/<dominio>/`).
   - **Existe** → vai **atualizar/mesclar** nele. NAO crie arquivo novo.
   - **Nao existe** → crie `docs/<dominio>.md` seguindo a estrutura abaixo.

## Fase 1 — Escrever / mesclar a doc do domínio

O arquivo do dominio contem TODAS as funcionalidades daquele dominio. Estrutura:

```markdown
# Domínio: <Dominio>

> Specs: [[feature-a]], [[feature-b]]

## Visão geral
<o que o dominio faz>

## Funcionalidades

### <Funcionalidade A>  (spec: SPEC-xxx-001)
- Método/rota, entrada, saída
- Regras: RN-01, RN-02, ...

### <Funcionalidade B>  (spec: SPEC-xxx-002)
...

## Regras de negócio
| Regra | Descrição | Spec |
|-------|-----------|------|
| RN-01 | ...       | SPEC-xxx-001 |

## Exemplos (curl)
<requests reais: sucesso + principais erros, com response esperada>

## Erros
| Código | Quando | HTTP |
|--------|--------|------|
```

Ao **adicionar uma funcionalidade nova** ao dominio: acrescente uma subsecao em
"Funcionalidades", novas linhas em "Regras" e "Erros", e novos "Exemplos" — **sem** apagar o
que ja existe e **sem** criar outro arquivo. Ao **alterar** uma funcionalidade existente
(ex.: nova `RN-xx` numa regra ja documentada): edite a subsecao correspondente no lugar.

## Fase 2 — Consistência

- Cada `RN-xx` da spec aparece na tabela de regras, com link para a spec de origem.
- Use os termos da linguagem ubiqua ([glossary](../../../specs/domain/glossary.md)); mesmo
  conceito = mesmo nome em doc, spec e codigo.
- Exemplos `curl` devem refletir o contrato real e ser copiaveis.

## Checklist

- [ ] Documentacao ficou no arquivo do **dominio** (nao um arquivo por funcionalidade)
- [ ] Conteudo anterior do dominio preservado (merge, nao overwrite)
- [ ] Toda `RN-xx` da spec listada com link para a spec
- [ ] Exemplos curl de sucesso e dos principais erros
- [ ] Termos consistentes com o glossario
