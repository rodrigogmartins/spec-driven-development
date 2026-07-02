---
name: generate-doc
description: Gera documentação para um endpoint seguindo as convenções do projeto creditcard-core
argument-hint: "[file-path] (opcional - sem argumento usa o arquivo aberto na IDE)"
allowed-tools: Read, Grep, Glob, Write, Bash
---

Monte uma documentação técnica para o endpoint [NOME DO ENDPOINT] do módulo [NOME DO MÓDULO], seguindo exatamente esta estrutura:

## [Nome do Módulo] - [Nome do Endpoint]

### Contexto
- Breve introdução explicando o propósito do endpoint no contexto do sistema creditcard-core.

### Endpoint
- Método HTTP + path completo
- Tabela com headers obrigatórios (com descrição e qual middleware resolve cada um)
- Request Body: listar todos os campos com tipo, obrigatoriedade e breve descrição. Indicar o arquivo e linhas onde o struct está definido.
- Response Body: estrutura JSON com os campos retornados. Indicar o arquivo e linhas onde o struct está definido.

### Registro da Rota
- Arquivo com caminho completo e linhas onde a rota é registrada
- Trecho de código do registro
- Explicar quais middlewares são aplicados e em qual ordem

### HTTP Handler
- Arquivo com caminho completo e linhas
- Nome do span de telemetria
- Lista numerada dos passos que o handler executa (sem detalhar internals de telemetria, apenas citar o nome do span)

### Command Handler (Camada de Negócio)
- Arquivo com caminho completo e linhas
- Nome do span de telemetria
- Se houver mais de um fluxo (decisão condicional), explicar a condição e separar em fluxos distintos

### Para CADA fluxo identificado, criar uma seção própria:

## Fluxo N — [Nome descritivo do fluxo]
- Explicar quando é ativado
- Tabela de passos numerados com descrição
- Para cada provider envolvido:
    - Arquivo do adapter com caminho completo e linhas
    - Nome do span de telemetria
    - Uma frase explicando o que é o provider
    - Lista numerada do que o adapter faz
    - Subseção "Endpoint externo chamado" com:
        - Arquivo do service com caminho completo e linhas
        - Nome do span de telemetria
        - Método + URL pattern
        - Tabela com: URL, Método, Autenticação, Content-Type, Body, Response esperada, Response body
- Diagrama Mermaid (flowchart TD) do fluxo específico

### Visão Geral (Alto Nível)
- Diagrama Mermaid simplificado mostrando a decisão entre os fluxos e o caminho geral do request até a response

### Cenários de Erro
- Tabela com colunas: HTTP Status, Código de Erro, Cenário, Descrição
- Cobrir: validação de input, entidades não encontradas, provider indisponível, operações não implementadas, conflitos, erros internos
- Indicar o arquivo e linhas onde o tratamento de erro está implementado

### Outras Responsabilidades
- Tabela com colunas: Responsabilidade, Momento, Descrição
- Cobrir: auditoria, persistência, race conditions, telemetria, e qualquer efeito além do propósito principal do endpoint

### Controle de Versão do Documento
- Tabela com colunas: Versão, Data, Autor, Descrição

---

Regras de formatação:

**Referências a arquivos (CRÍTICO — seguir à risca):**
- SEMPRE usar o caminho completo a partir da raiz do projeto, NUNCA abreviar
- Envolver referências em backticks (inline code), NÃO usar links markdown
- Formato: `` `caminho/completo/do/arquivo.go:linhas` ``
- Exemplo CORRETO: `internal/features/card_management/contracts/errors.go:105-113`
- Exemplo ERRADO: `errors.go:105-113` ← caminho abreviado
- Exemplo ERRADO: `[internal/features/.../errors.go:105-113](...)` ← link markdown, não usar
- Em tabelas, usar o mesmo formato completo com backticks na coluna de arquivo

**Telemetria:**
- Citar nomes de spans em uma linha "Telemetria: span `nome-do-span`", sem detalhar a inicialização

**Estrutura:**
- Providers devem ser explicados em uma frase antes do detalhamento técnico
- Diagramas Mermaid: um por fluxo + um de visão geral de alto nível
- Tabelas para informações estruturadas, listas numeradas para passos sequenciais
- NÃO usar linhas horizontais (`---` / `<hr>`) para separar seções. Os próprios headings (`##`, `###`) já fazem a separação visual

**Saída:**
- A documentação deve ser exibida no próprio prompt, será copiada para o Confluence
- Utilize ortografia correta, com acentuação e concordâncias verbais, em linguagem de fácil compreensão