---
name: create-spec
description: Transforma uma definicao de negocio em uma especificacao de dominio versionada (Markdown + EARS) seguindo o template da POC. Entrevista o usuario nos pontos ambiguos antes de escrever.
argument-hint: "Descreva a feature/regra de negocio que deseja especificar"
allowed-tools: Read, Grep, Glob, Write, Edit, AskUserQuestion
---

# Criar Especificação

Voce transforma uma definicao de negocio (`$ARGUMENTS`) em uma spec versionada. A spec — nao
o codigo — e a fonte de verdade. NAO escreva codigo nesta skill.

Leia primeiro: [CLAUDE.md](../../../CLAUDE.md) e [specs/README.md](../../../specs/README.md).

## Fase 0 — Entender e desambiguar

1. Leia `$ARGUMENTS`. Identifique se e uma **feature** (caso de uso/endpoint → vai para
   `specs/features/`) ou uma **entidade de dominio** (→ `specs/domain/`).
2. Leia [specs/domain/glossary.md](../../../specs/domain/glossary.md) e as specs existentes em
   `specs/features/` para reaproveitar linguagem ubiqua e nao duplicar conceitos.
3. Use **AskUserQuestion** para resolver as ambiguidades que impedem uma spec testavel.
   Pergunte apenas o que nao da para inferir. Foque em:
   - Gatilhos e condicoes de cada regra (o que dispara? o que acontece se nao?)
   - Caminhos de erro e o status HTTP esperado de cada um
   - Invariantes ("isso e sempre verdade?")
   - Fronteira de escopo (o que NAO entra)
   Se o usuario ja deu tudo, pule as perguntas.

## Fase 1 — Escrever a spec

1. Copie o template adequado:
   - feature → [specs/_templates/feature.spec.md](../../../specs/_templates/feature.spec.md)
   - dominio → [specs/_templates/domain.spec.md](../../../specs/_templates/domain.spec.md)
2. Preencha TODAS as secoes. Regras de negocio em **EARS** (ver cheat-sheet no README), uma
   por linha, com id `RN-xx` (ou `INV-xx` para invariantes de dominio).
3. Cada caso de uso (Given/When/Then) deve referenciar a(s) `RN-xx` que exercita. Cubra
   happy path + todos os caminhos de erro.
4. Use os termos do glossario. Se introduzir um termo novo, **adicione-o ao glossario**.
5. `Status: draft`. Spec ID sequencial por modulo (`SPEC-<modulo>-<nnn>`).
6. Salve em `specs/features/<nome-kebab>.spec.md` ou `specs/domain/<entidade>.spec.md`.

## Fase 2 — Revisar com o usuario

Apresente um resumo: regras (`RN-xx`), erros e o que ficou fora de escopo. Pergunte se esta
correto. Lembre que, apos validacao de negocio, ele deve mudar `Status` para `approved`
antes de rodar `/implement-spec`.

## Checklist

- [ ] Toda regra esta em EARS e tem id `RN-xx`/`INV-xx`
- [ ] Todo caso de uso referencia ao menos uma regra
- [ ] Toda condicao de erro tem codigo, HTTP e regra associada
- [ ] Secao "Fora de escopo" preenchida
- [ ] Termos novos adicionados ao glossario
- [ ] `Status: draft`
