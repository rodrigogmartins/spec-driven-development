---
name: code-review
description: Faz code review de codigo Go seguindo as convencoes do projeto creditcard-core, analisando seguranca, padroes e qualidade
argument-hint: "[file-path] (opcional - sem argumento revisa arquivos alterados na branch)"
allowed-tools: Read, Grep, Glob, Bash, AskUserQuestion
---

# Code Review

## Criterios de aceite

Antes de iniciar o review, **pergunte ao usuario** (usando AskUserQuestion) se ele deseja fornecer os criterios de aceite da task/story relacionada. Apresente as opcoes:

- **"Sim, vou colar"**: aguarde o usuario colar os criterios. Depois de recebe-los, use-os como criterio adicional de revisao (secao "Aderencia aos criterios de aceite" no output).
- **"Nao, revisar sem AC"**: prossiga com o review usando apenas os criterios tecnicos padrao.

Se o usuario fornecer os criterios de aceite, valide no review:
- Cada criterio de aceite esta coberto pelo codigo alterado?
- Algum criterio esta parcialmente implementado ou ausente?
- Ha codigo que nao se relaciona com nenhum criterio (scope creep)?

Adicione uma secao extra no output do review:

```
## Aderencia aos criterios de aceite

| Criterio | Status | Observacao |
|----------|--------|------------|
| AC 1: descricao | Atendido / Parcial / Ausente | detalhes |
| AC 2: descricao | Atendido / Parcial / Ausente | detalhes |
```

## Contexto da branch

- Branch atual: !`git branch --show-current`
- Arquivos alterados na branch (vs develop): !`git diff --name-only develop...HEAD -- '*.go' 2>/dev/null`
- Arquivos com alteracoes nao commitadas: !`git diff --name-only HEAD -- '*.go' 2>/dev/null`

## Determinar escopo do review

Siga esta logica para decidir o que revisar:

1. **Se `$ARGUMENTS` foi fornecido**: revise apenas o arquivo ou arquivos especificados
2. **Se nenhum argumento foi passado**:
   - Verifique se a branch atual tem prefixo `feature/`
   - Se sim: revise **todos os arquivos `.go` alterados** na branch comparado com `develop` (tanto commitados quanto nao commitados)
   - Se nao: informe o usuario que precisa passar um arquivo como argumento ou estar em uma branch `feature/*`

Para obter o diff completo dos arquivos alterados na branch, use:

```bash
git diff develop...HEAD -- <arquivo.go>
```

Para alteracoes nao commitadas:

```bash
git diff HEAD -- <arquivo.go>
```

Revise apenas arquivos `.go` (ignore `.md`, `.yaml`, `.json`, etc.)

## Antes de comecar

1. Para cada arquivo alterado, obtenha **apenas o diff** (nao o arquivo completo):
   - Alteracoes commitadas na branch: `git diff develop...HEAD -- <arquivo.go>`
   - Alteracoes nao commitadas: `git diff HEAD -- <arquivo.go>`
   - Combine ambos para ter a visao completa das mudancas
2. **Revise SOMENTE as linhas alteradas** (adicionadas/modificadas no diff). Linhas que nao fazem parte do diff estao fora do escopo — nao reporte problemas nelas
3. Se precisar de contexto adicional para entender uma alteracao (ex: assinatura de interface, tipo de struct), leia apenas os trechos necessarios dos arquivos relacionados
4. Identifique o contexto: handler, command, repository, provider, test?

## Criterios de revisao

### 1. Seguranca (CRITICO)

- **Dados sensiveis**: PAN, CVV, CPF, tokens nao devem aparecer em logs
  - Verificar chamadas a `telemetry.LogInfo`, `telemetry.LogError`, `fmt.Sprintf`, `log.*`
  - Dados sensiveis so devem trafegar em memoria, nunca persistidos em texto claro sem necessidade
- **Injecao**: inputs de usuario validados antes de usar em queries, comandos shell, etc.
- **Autorizacao**: verificar se `organizationID` e validado nos endpoints
- **Secrets em codigo**: nenhuma chave, token ou credencial hardcoded

### 2. Tratamento de erros

- Erros nunca ignorados silenciosamente (sem `_ = funcao()` para erros relevantes)
- Erros envelopados com contexto: `fmt.Errorf("contexto: %w", err)`
- Uso correto dos error types do projeto (`OnboardingError`, `CardError`, etc.)
- Flag `retryable` correta para erros transientes vs permanentes
- Erros de provider/repositorio mapeados para erros de dominio

### 3. Padroes do projeto

- **Vertical slice**: codigo organizado por feature, nao por camada
- **Handler**: recebe request, delega para command/service, retorna response
  - Nao deve conter logica de negocio
  - Deve iniciar span de tracing: `telemetry.StartControllerTracer()`
- **Command/Query**: contem logica de negocio
  - Recebe interfaces (nao implementacoes concretas)
  - Retorna tipos do dominio, nao tipos de provider
- **Repository**: acesso a dados via interfaces abstratas
- **Provider**: integracoes externas via interface + factory pattern
- **DI**: Uber FX, constructor injection via `NewHandler(deps...)`

### 4. Observabilidade

- Spans de tracing em operacoes relevantes (`telemetry.GetTracer()`)
- Logs estruturados com `telemetry.LogInfo/LogError` e mapa de campos
- Attributes tipados nos spans: `attribute.String()`, `attribute.Int()`
- Sem `fmt.Println` ou `log.Println` - usar apenas telemetry

### 5. Qualidade de codigo

- **Nomenclatura**: construtores `New*()`, metodos `Handle()`, queries `Find*()`, `List*()`
- **Interfaces**: definidas onde sao consumidas, nao onde sao implementadas
- **Nil safety**: verificar nil em ponteiros antes de acessar campos
- **Context**: propagado corretamente entre camadas
- **Concorrencia**: goroutines com tratamento correto de context e cancel
- **Recursos**: `defer span.End()`, `defer rows.Close()`, etc.

### 6. Testes (se revisando testes)

- Cobertura dos caminhos de erro
- Mocks assertivos (evitar `mock.Anything` desnecessario)
- `AssertExpectations(t)` chamado
- Nomenclatura GIVEN/WHEN/THEN
- Sem dados sensiveis reais nos testes
- Testes isolados (sem dependencia de ordem de execucao)

### 7. SQS/Messaging (se aplicavel)

- Escolha correta: FIFO vs standard (FIFO so se dedup nativa necessaria)
- Payload serializado como JSON valido
- Erro de envio tratado (nao silenciado)
- Idempotencia: event_id unico, consumer preparado para reprocessamento

## Formato da saida

Organize o review em secoes com severidade:

### Critico (deve corrigir)
Problemas de seguranca, perda de dados, bugs evidentes.

### Importante (deveria corrigir)
Erros de padrao, tratamento de erro ausente, observabilidade faltando.

### Sugestao (considerar)
Melhorias de legibilidade, performance, simplificacao.

### Positivo
Destaque o que esta bem feito - boas praticas, boa cobertura, etc.

Para cada item, inclua:
- **Arquivo e linha**: `arquivo.go:42`
- **Problema**: descricao clara e concisa
- **Sugestao**: como corrigir, com exemplo de codigo se relevante

## Exemplo de output

```
## Critico

### handler.go:87 - CPF exposto em log
O campo `fiscalID` (CPF) esta sendo logado em texto claro.

**Antes:**
telemetry.LogInfo(ctx, "customer created", map[string]interface{}{
    "cpf": payload.KYC.FiscalID,
})

**Depois:**
telemetry.LogInfo(ctx, "customer created", map[string]interface{}{
    "customer_id": customer.ID,
})

---

## Importante

### handler.go:112 - Erro de provider nao envelopado
O erro do card provider e retornado sem contexto.

**Antes:** return err
**Depois:** return fmt.Errorf("fetch card sensitive data: %w", err)

---

## Positivo

- Boa separacao de responsabilidades entre handler e orchestrator
- Testes cobrem todos os caminhos de erro
- Uso correto de mock.MatchedBy para validacao de payload SQS
```
