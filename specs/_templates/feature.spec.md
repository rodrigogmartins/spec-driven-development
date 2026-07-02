# Feature: <nome da feature>

> **Spec ID:** SPEC-<modulo>-<nnn>
> **Status:** draft  <!-- draft | approved | implemented -->
> **Módulo alvo:** `internal/features/<modulo>`
> **Entidades de domínio:** [[<entidade>]] (ver specs/domain/)

## 1. Contexto de negócio

_Por que esta feature existe, quem a usa e qual valor entrega. 2-4 frases. Sem detalhes
técnicos._

## 2. Regras de negócio (EARS)

_Uma regra por linha. Cada uma com id `RN-xx`. Ver convenção em [../README.md](../README.md)._

- **RN-01:** WHEN `<gatilho>`, THE SYSTEM SHALL `<resposta>`.
- **RN-02:** IF `<condição>`, THEN THE SYSTEM SHALL `<resposta>`.
- **RN-03:** THE SYSTEM SHALL `<invariante sempre verdadeiro>`.

_Regra complexa → tabela de decisão:_

| Condição A | Condição B | Resultado esperado |
|------------|------------|--------------------|
| ...        | ...        | ...                |

## 3. API / Contrato

| Item        | Valor |
|-------------|-------|
| Método      | `GET` / `POST` / `PATCH` / ... |
| Rota        | `/api/v1/...` |
| Auth        | header `Organization-Id` (e `Card-Type` se aplicável) |

**Entrada** (path / query / body):

```
<campo>  <tipo>  <obrigatório?>  <validação>
```

**Saída (sucesso):**

```json
{ "data": { } }
```

## 4. Casos de uso (Given/When/Then)

_Cada cenário referencia as `RN-xx` que exercita. Cobrir happy path + caminhos de erro._

- **CAU-01 (RN-01):** GIVEN `<estado inicial>` WHEN `<ação>` THEN `<resultado>`.
- **CAU-02 (RN-02):** GIVEN `<...>` WHEN `<...>` THEN `<erro esperado>`.

## 5. Erros de domínio

| Código          | Quando ocorre                          | HTTP | Regra |
|-----------------|----------------------------------------|------|-------|
| `EXEMPLO_ERROR` | descrição da condição                  | 422  | RN-02 |

## 6. Fora de escopo

_O que esta spec deliberadamente NÃO cobre (evita scope creep)._

- ...

## 7. Rastreabilidade (preenchido por /implement-spec)

- **Implementação:** `internal/features/<modulo>/<endpoint>/`
- **Testes:** `..._integration_test.go`, `..._test.go`
- **Doc:** collection Postman / doc do endpoint
- **Cobertura de regras:** RN-01 ✓ · RN-02 ✓ · RN-03 ✓
