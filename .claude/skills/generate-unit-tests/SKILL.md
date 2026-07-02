---
name: unit-tests
description: Gera testes unitarios Go com testify seguindo as convencoes do projeto creditcard-core
argument-hint: "[file-path] (opcional - sem argumento usa o arquivo aberto na IDE)"
allowed-tools: Read, Grep, Glob, Write, Bash
---

# Gerar Testes Unitarios

## Determinar arquivo alvo

Siga esta logica para decidir qual arquivo testar:

1. **Se `$ARGUMENTS` foi fornecido**: use o caminho passado como argumento
2. **Se nenhum argumento foi passado**: use o arquivo atualmente aberto na IDE do usuario (disponivel na conversa via tag `ide_opened_file`). Se nenhum arquivo estiver aberto, pergunte ao usuario qual arquivo deseja testar.

Valide que o arquivo alvo:

- Existe e e um arquivo `.go`
- Nao e um arquivo de teste (`_test.go`) - se for, informe o usuario e pergunte se quer gerar testes para o arquivo de implementacao correspondente

## Antes de comecar

1. Leia o arquivo alvo para entender a estrutura, dependencias e interfaces
2. Identifique todas as interfaces usadas como dependencias (repositorios, providers, services)
3. Verifique se ja existe um `mocks_test.go` ou diretorio `mocks/` no pacote
4. Leia testes existentes no pacote para manter consistencia de estilo

## Regras obrigatorias

### Framework e imports
- Usar `testify/assert` para assertions e `testify/mock` para mocks
- Usar `github.com/google/uuid` para IDs de teste
- Usar `net/http/httptest` e `github.com/gin-gonic/gin` para testes de handler HTTP
- Para handlers Gin, configurar test context com `gin.CreateTestContext(httptest.NewRecorder())`

### Estrutura dos testes
- Usar subtests com `t.Run()` e nomenclatura **GIVEN/WHEN/THEN**. `GIVEN {scnario/context} WHEN {tested method call} THEN {expected result/behavior}`
  ```go
  t.Run("GIVEN a valid payload WHEN call handler method THEN returns 200", func(t *testing.T) {
  ```
- Seguir padrao **AAA** (Arrange, Act, Assert) com comentarios separando cada secao
- Nomenclatura da funcao: `TestNomeFuncao_Scenario` (ex: `TestHandle_Success`, `TestHandle_ProviderError`)
- Nomes de testes devem estar em inglês

### Mocks
- Mocks manuais no proprio arquivo `mocks_test.go` (mesmo pacote de teste)
- Seguir o padrao de nil-check no retorno de ponteiros:
  ```go
  func (m *MockRepo) FindByID(ctx context.Context, id uuid.UUID) (*Entity, error) {
      args := m.Called(ctx, id)
      if args.Get(0) == nil {
          return nil, args.Error(1)
      }
      return args.Get(0).(*Entity), args.Error(1)
  }
  ```
- Usar `mock.MatchedBy(func...)` para validar conteudo de argumentos complexos (JSON, structs)
- Evitar `mock.Anything` quando possivel - ser assertivo nos argumentos esperados
- Sempre chamar `mockObj.AssertExpectations(t)` no final dos testes

### Cobertura obrigatoria
- **Happy path**: fluxo completo de sucesso
- **Erros de cada dependencia**: testar falha em cada `.On()` (repositorio, provider, messaging, etc.)
- **Validacao de input**: payloads invalidos, campos obrigatorios ausentes
- **Edge cases**: listas vazias, nil, UUID invalido, strings vazias

### Seguranca nos testes
- Nunca usar CPFs, PANs ou dados reais - usar valores ficticios como `"00000000000"`, `"4111111111111111"`
- Nunca usar chaves ou tokens reais

### Padrao de erro do projeto
- O projeto usa error types customizados com codigo, step e flag retryable
- Validar tipo de erro quando relevante com `errors.Is()` ou `errors.As()`
- Validar mensagem de erro com `assert.Contains(t, err.Error(), "expected message")`

## Estrutura de saida

Para cada arquivo de teste, gerar:

1. **`mocks_test.go`** (se nao existir): todos os mocks necessarios
2. **`handler_test.go`** ou **`command_test.go`**: testes seguindo a estrutura abaixo

```go
package feature_name

import (
    "context"
    "testing"
    // imports necessarios
)

func TestHandle_Success(t *testing.T) {
    // Arrange
    mockRepo := new(MockRepository)
    mockRepo.On("Method", expectedArgs...).Return(expectedResult, nil)

    handler := NewHandler(mockRepo)
    // setup gin context se for handler HTTP

    // Act
    result, err := handler.Handle(ctx, input)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, expected, result)
    mockRepo.AssertExpectations(t)
}

func TestHandle_RepositoryError(t *testing.T) {
    // Arrange
    mockRepo := new(MockRepository)
    mockRepo.On("Method", mock.Anything).Return(nil, errors.New("db error"))

    handler := NewHandler(mockRepo)

    // Act
    _, err := handler.Handle(ctx, input)

    // Assert
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "expected context")
    mockRepo.AssertExpectations(t)
}
```

## Checklist final

- [ ] Todos os caminhos de erro testados
- [ ] Mocks assertivos (sem mock.Anything desnecessario)
- [ ] AssertExpectations chamado em todos os testes
- [ ] Nenhum dado sensivel real nos testes
- [ ] Nomenclatura GIVEN/WHEN/THEN nos subtests
- [ ] Compila sem erros (`go build ./...`)
- [ ] Testes passam (`go test ./path/to/package/...`)
