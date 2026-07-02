# Domínio: <Entidade>

> **Status:** draft  <!-- draft | approved -->
> **Usada por:** [[feature-a]], [[feature-b]]

## 1. Definição

_O que esta entidade representa no negócio. 1-3 frases. Adicione o termo ao
[glossário](glossary.md)._

## 2. Atributos

| Atributo     | Tipo        | Descrição                          | Obrigatório |
|--------------|-------------|------------------------------------|-------------|
| `id`         | UUID        | identificador único                | sim         |
| ...          | ...         | ...                                | ...         |

## 3. Invariantes

_Condições que são SEMPRE verdadeiras para esta entidade, independente da feature.
Usam EARS no padrão ubíquo._

- **INV-01:** THE SYSTEM SHALL garantir que `<invariante>`.
- **INV-02:** THE SYSTEM SHALL garantir que `<invariante>`.

## 4. Estados e transições (se aplicável)

| Estado     | Pode ir para         | Gatilho            |
|------------|----------------------|--------------------|
| `ATIVO`    | `BLOQUEADO`          | bloqueio manual    |
| `BLOQUEADO`| `ATIVO`              | desbloqueio        |

## 5. Relacionamentos

- pertence a [[<outra entidade>]] via `<campo>`
- possui N [[<outra entidade>]]
