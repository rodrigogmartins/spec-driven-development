# Especificações (`specs/`)

As specs são a **fonte de verdade** desta POC. O código é derivado delas, não o contrário.
Leia a [constituição](../CLAUDE.md) antes de escrever a primeira spec.

## Tipos de spec

| Pasta                     | O que descreve                                              | Template                          |
|---------------------------|------------------------------------------------------------|-----------------------------------|
| [domain/](domain/)        | Entidades, invariantes e linguagem ubíqua (glossário)      | [_templates/domain.spec.md](_templates/domain.spec.md)  |
| [features/](features/)    | Um caso de uso / endpoint, com regras, cenários e erros    | [_templates/feature.spec.md](_templates/feature.spec.md) |
| [bugs/](bugs/)            | Defeitos encontrados numa feature, triados e rastreáveis   | [_templates/bug.spec.md](_templates/bug.spec.md) |

Regra de granularidade: **uma spec de feature = uma unidade de valor entregável**
(normalmente 1 endpoint, às vezes 2-3 endpoints muito acoplados). Entidades de domínio
compartilhadas por várias features vivem em `domain/`, não duplicadas em cada feature.

## Fluxo de trabalho

1. **Escrever** — `/create-spec "<descrição de negócio>"`. A skill entrevista você nos
   pontos ambíguos e preenche o template. A spec nasce como `Status: draft`.
2. **Aprovar** — revise com negócio. Quando validada, mude para `Status: approved`.
3. **Implementar** — `/implement-spec specs/features/<nome>.spec.md`. Gera código,
   testes e doc no padrão `creditcard-core`, com rastreabilidade das `RN-xx`.
4. **Fechar** — após código + testes + doc passarem, mude para `Status: implemented`.

## Evoluir o que já existe: bugs e mudanças de regra

Feature já `implemented` também muda — de duas formas, e as duas entram pela spec:

- **Bug (reativo).** Comportamento errado em produção. `/report-bug` reproduz e **tria**: ou o
  código diverge da spec (corrige o código + teste de regressão), ou a spec tem lacuna (corrige
  a spec primeiro, depois re-implementa). Ver [bugs/README.md](bugs/README.md).
- **Mudança de regra (proativa).** O negócio decide alterar uma `RN-xx` (novo teto, nova faixa,
  novo enum). Edite a regra na spec e rode `/implement-spec` de novo — código, testes e doc são
  re-derivados. Nunca edite o "quê" direto no código (princípio 4: _a spec ganha_).

> Roteiro passo a passo dos dois fluxos (e da criação/edição de spec) em
> [../RUNBOOK.md](../RUNBOOK.md).

## Como escrever boas regras de negócio: notação EARS

Regras (`RN-xx`) usam **EARS** (Easy Approach to Requirements Syntax) — prosa controlada,
uma frase por regra. É testável sem ser rígido. Use o padrão que couber:

| Padrão       | Forma                                                                 | Exemplo |
|--------------|-----------------------------------------------------------------------|---------|
| Ubíquo       | THE SYSTEM SHALL `<resposta>`                                          | O sistema SHALL registrar toda transferência em log de auditoria. |
| Event-driven | WHEN `<gatilho>`, THE SYSTEM SHALL `<resposta>`                       | WHEN o valor solicitado excede o limite, o sistema SHALL recusar com `LIMIT_EXCEEDED`. |
| State-driven | WHILE `<estado>`, THE SYSTEM SHALL `<resposta>`                       | WHILE a conta estiver bloqueada, o sistema SHALL recusar saques. |
| Condicional  | IF `<condição>`, THEN THE SYSTEM SHALL `<resposta>`                   | IF o cliente não tem fatura aberta, THEN o sistema SHALL retornar lista vazia. |
| Opcional     | WHERE `<feature presente>`, THE SYSTEM SHALL `<resposta>`             | WHERE o cartão é internacional, o sistema SHALL exigir o header `Card-Type`. |

Escreva em português; mantenha o verbo modal (`SHALL`/`DEVE`) explícito — é o que torna a
regra verificável. Regra com lógica complexa pode virar **tabela de decisão** ou ganhar
cenários **Given/When/Then** na seção de casos de uso. Você nunca briga com o formato:
simples = uma linha; complexo = tabela.

## Rastreabilidade

Cada `RN-xx` deve aparecer:
- no **código**, como comentário na linha/bloco que a implementa: `// RN-03: ...`
- no **teste**, no nome do subteste: `t.Run("RN-03: GIVEN ... WHEN ... THEN ...", ...)`

`/implement-spec` faz isso automaticamente. Uma `RN-xx` sem teste = feature incompleta.
