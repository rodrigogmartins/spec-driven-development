# Documentação (`docs/`)

Documentação de **referência** da aplicação — como cada funcionalidade se comporta e como
chamá-la. É derivada das [specs](../specs/) e do código; a spec continua sendo a fonte de
verdade (o "porquê"), a doc é o "como funciona / como usar".

## Regra de organização: um domínio, um lugar

> A documentação de um mesmo domínio fica **junta**. Um arquivo por domínio
> (`docs/<dominio>.md`); quando crescer demais, vira uma pasta (`docs/<dominio>/`).
> **Nunca** um arquivo solto por funcionalidade.

Adicionar comportamento a um domínio = **editar o doc daquele domínio**, não criar um novo.
Assim quem lê encontra tudo de um domínio num lugar só, e o histórico do domínio fica coeso.

```text
docs/
├── README.md
└── credit-analysis.md        ← TODA a funcionalidade do domínio de análise de crédito
                                 (endpoint, regras RN-xx, exemplos curl, erros)
```

## O que cada doc de domínio contém

1. **Visão geral** — o que o domínio faz, em 2-4 frases.
2. **Funcionalidades / endpoints** — método, rota, entrada, saída de cada uma.
3. **Regras de negócio** — lista de `RN-xx` com link para a spec de origem.
4. **Exemplos** — chamadas `curl` reais (sucesso + principais erros).
5. **Erros** — tabela de código → quando ocorre → HTTP.

## Como manter

A skill [`/document-feature`](../.claude/skills/document-feature/SKILL.md) gera e atualiza
estes docs a partir da spec + código, sempre **mesclando no arquivo do domínio existente**.
O `/implement-spec` a invoca automaticamente; uma feature só é `implemented` com a doc do
seu domínio atualizada.
