---
marp: true
theme: uncover
paginate: true
style: |
  section {
    text-align: left;
    padding: 50px 70px;
  }

  h1, h2, h3 {
    text-align: left;
  }

  p, ul, ol {
    text-align: left;
  }

  blockquote {
    color: #666;
    font-style: italic;
  }
---

<!-- _paginate: false -->

## Spec-Driven Development

<br/>
<br/>

> Especificações como ponto de partida para desenvolver software com IA.

---

#### Se a IA consegue escrever código em segundos

#### por que ainda gastamos dias implementando uma funcionalidade?

---

## O desenvolvimento mudou

**Antes**
Pessoa → Código

<br>

**Hoje**
Pessoa → IA → Código

---

### O que é uma especificação?

Uma descrição estruturada do comportamento esperado do sistema.

<br/>

```text
Feature
Cadastro de usuário

Regras
- e-mail único
- senha mínima de 8 caracteres
- retornar JWT
```

---

## O código ficou barato.

Mas existe um recurso que continua caro:

- contexto
- regras de negócio
- requisitos
- decisões

<br />

> Quanto melhor o contexto, melhor o resultado.

---

### O que a IA realmente precisa?

**❌ Apenas um prompt**

> Crie um endpoint de login.

<br />

**✅ Contexto estruturado**

- objetivo
- regras
- restrições
- critérios de aceite

---

### Spec-Driven Development

A especificação deixa de ser documentação.

Ela passa a ser a **fonte de verdade**.

<br/>

```
Ideia → Especificação → IA → Código → Testes
```

---

## O que muda?

<br/>

| Tradicional                     | Spec-Driven                              |
| ------------------------------- | ---------------------------------------- |
| Código inicia o desenvolvimento | A especificação inicia o desenvolvimento |
| IA recebe prompts               | IA recebe contexto                       |
| Documentação acompanha          | Documentação nasce primeiro              |

---

## Benefícios

- Menos ambiguidades
- Contexto reutilizável
- Melhor colaboração com IA
- Documentação mais consistente

---

### Quando usar?

| Vale quando       | Não recomendado |
| ----------------- | --------------- |
| Domínio complexo  | MVP             |
| Equipes           | scripts         |
| Manutenção longa  | protótipos      |
| Uso intenso de IA | CRUD simples    |

---

## O ecossistema

Ainda não existe uma única implementação.

- Kiro
- Spec Kit
- Tessl

<br/>

> Diferentes ferramentas. A mesma ideia.

---

## Demonstração

Uma POC em Go (padrão de produção): specs → skills → código + testes + doc.

<br/>

1. Criar uma **spec nova**
2. **Editar** uma spec (antes do código)
3. Lidar com um **bug** — a spec ou o código?
4. **Alterar uma regra** já implementada

---

### 1 · Criar uma spec nova

> Descrevo o negócio. A IA entrevista, escreve a spec em EARS e só então gera código.

```
/create-spec  →  approved  →  /implement-spec
```

Nada de Go até a regra estar acordada no markdown.

---

### 2 · Editar uma spec

> O negócio mudou de ideia **antes** de aprovar.

O diff está inteiro em `specs/`. Mudar de ideia aqui é barato — mudar depois, no código e nos
testes, é caro.

---

### 3 · Lidar com um bug

> A pergunta não é "onde está o bug no código?".

É **quem está errado — o código ou a spec?**

- código diverge da spec → conserta o código + teste de regressão
- lacuna na spec → conserta a **spec primeiro**, depois re-implementa

_A spec ganha._

---

### 4 · Alterar uma regra implementada

> Novo teto, nova faixa, novo tier.

Edita a `RN-xx` na spec → `/implement-spec` re-deriva código, testes e doc.

Uma mudança de negócio entra por **um lugar só**.

---

## A ideia central

<br/>

> A especificação é a fonte de verdade.
> O código, os testes e a doc são **derivados** dela.

<br/>

Mesmo os bugs e as mudanças entram pela spec.