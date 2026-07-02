---
name: generate-or-update-endpoint
description: Cria ou atualiza um endpoint HTTP no creditcard-core, atualiza a collection Postman e gera testes de integracao
argument-hint: "Descreva o endpoint desejado: metodo, rota, comportamento e validacoes"
allowed-tools: Read, Grep, Glob, Write, Edit, Bash, Agent, TaskCreate, TaskUpdate, TaskGet, TaskList
---

# Criar ou Atualizar Endpoint

Voce deve executar 3 fases sequenciais. Cada fase so deve comecar apos a anterior estar completa e compilando.

Use TaskCreate para criar tarefas de acompanhamento e TaskUpdate para marcar progresso.

## Fase 0 — Entender o pedido e explorar o codebase

Antes de qualquer implementacao:

1. **Leia o argumento do usuario** (`$ARGUMENTS`). Se estiver vago, pergunte esclarecimentos sobre: metodo HTTP, rota exata, parametros (path, query, body), validacoes, entidades envolvidas e regras de negocio.

2. **Explore o codebase** para entender os padroes existentes. Voce DEVE ler os seguintes tipos de arquivo antes de comecar:

   - **Router/Module**: `internal/features/<modulo>/module.go` — como rotas sao registradas, quais middlewares sao aplicados, quais handlers existem
   - **FX (DI)**: `internal/features/<modulo>/fx.go` — como dependencias sao injetadas, quais factory functions existem
   - **Handler HTTP existente**: um handler `.go` dentro do modulo que siga o padrao `HTTPHandler` + `Handler` (camada HTTP e camada de negocio separadas)
   - **Contracts/Errors**: `internal/features/<modulo>/contracts/errors.go` e `internal/features/<modulo>/shared/errors.go` — error codes e constructors existentes
   - **Repositorios e interfaces**: identificar quais repositorios e interfaces serao necessarios e verificar se ja existem
   - **Tipos de dominio**: structs das entidades envolvidas (ex: Statement, Customer, CreditLine)

3. **Identifique o modulo correto**: o endpoint deve ser adicionado no modulo existente que faz mais sentido (ex: `/api/v1/invoices/...` pertence ao modulo `invoice`).

## Fase 1 — Implementar o Endpoint

### Estrutura de arquivos

Para um **novo endpoint**, crie um pacote dentro do modulo:

```
internal/features/<modulo>/<nome_do_endpoint>/
  handler.go   — logica de negocio (Query/Command struct, Handler struct, NewHandler, Handle method)
  http.go      — adaptador HTTP Gin (HTTPHandler struct, NewHTTPHandler, Handle method, handleError)
```

Para **atualizar um endpoint existente**, modifique os arquivos do pacote ja existente.

### Padrao obrigatorio — handler.go (camada de negocio)

```go
package <nome_do_endpoint>

type Query struct {  // ou Command para mutacoes
    CampoURI    string `uri:"param-name" binding:"required"`
    CampoQuery  string `form:"query_param"`
    OrganizationID uuid.UUID
}

type Response struct {
    // campos do response
}

type Handler struct {
    // dependencias como interfaces (nunca implementacoes concretas)
    obs telemetry.Emitter
}

func NewHandler(deps...) *Handler {
    return &Handler{
        // atribuir dependencias
        obs: telemetry.New("<nome-do-endpoint>", telemetry.TypeUseCase),
    }
}

func (h *Handler) Handle(ctx context.Context, q Query) (*Response, error) {
    ctx, span := h.obs.Start(ctx, "<nome-do-endpoint>-query")
    defer span.End()
    // logica de negocio
}
```

### Padrao obrigatorio — http.go (adaptador HTTP)

```go
package <nome_do_endpoint>

type HTTPHandler struct {
    handler *Handler
    obs     telemetry.Emitter
}

func NewHTTPHandler(handler *Handler) *HTTPHandler {
    return &HTTPHandler{
        handler: handler,
        obs:     telemetry.New("<nome-do-endpoint>", telemetry.TypeHTTP),
    }
}

func (h *HTTPHandler) Handle(c *gin.Context) {
    ctx, span := h.obs.StartFromGin(c, "handle")
    defer span.End()

    organizationID := middleware.GetOrganizationID(c)
    // bind URI/Query/Body
    // chamar h.handler.Handle(ctx, input)
    // retornar c.JSON(status, response.NewWrappedResponse(result))
}

func (h *HTTPHandler) handleError(c *gin.Context, ctx context.Context, err error) {
    var domainErr *internalErrors.DomainError
    if errors.As(err, &domainErr) {
        h.obs.Error(ctx, "...", telemetry.String("error_code", string(domainErr.Code)), ...)
        c.JSON(domainErr.StatusCode, response.NewErrorResponse(string(domainErr.Code), domainErr.Message))
        return
    }
    h.obs.Error(ctx, "Unexpected error", telemetry.Err(err))
    c.JSON(http.StatusInternalServerError, response.NewErrorResponse(string(internalErrors.CodeInternalError), "internal error"))
}
```

### Erros de dominio

Se o endpoint precisar de novos error codes:

1. Adicione a constante em `internal/features/<modulo>/shared/errors.go`
2. Adicione o constructor em `internal/features/<modulo>/contracts/errors.go`
3. Reutilize error codes e constructors existentes sempre que possivel

### Wiring (DI e rotas)

1. **module.go**: adicionar o campo do handler na struct `Module`, atualizar `NewModule` (parametro + atribuicao), registrar a rota em `RegisterRoutes`
2. **fx.go**: adicionar import do pacote, adicionar `fx.Provide(newFactory)` no `FxModule`, criar a factory function `newFactory(deps...) *pkg.HTTPHandler`

### Validacao

Apos implementar, execute:

```bash
go build ./...
```

A Fase 1 so esta completa quando o build passa sem erros.

## Fase 2 — Atualizar Collection Postman

O arquivo da collection e `postman/Invoice_API.postman_collection.json` (ou a collection do modulo correspondente no diretorio `postman/`).

### O que atualizar

1. **Descricao da collection** (`info.description`): adicionar o novo endpoint na tabela de endpoints
2. **Novo item** no array `item[]`: adicionar o endpoint com a estrutura abaixo

### Estrutura obrigatoria de um item Postman

```json
{
    "name": "Nome descritivo do endpoint",
    "event": [
        {
            "listen": "test",
            "script": {
                "exec": ["// scripts de teste Postman validando a response"],
                "type": "text/javascript"
            }
        }
    ],
    "request": {
        "method": "GET|POST|PATCH|PUT|DELETE",
        "header": [
            { "key": "Organization-Id", "value": "{{organization_id}}", "type": "text" }
        ],
        "url": {
            "raw": "{{base_url}}/api/v1/...",
            "host": ["{{base_url}}"],
            "path": ["api", "v1", ...]
        },
        "description": "Documentacao completa do endpoint em markdown"
    },
    "response": [
        // exemplos de response para cada cenario (sucesso + erros)
    ]
}
```

### Respostas de exemplo obrigatorias

Para cada endpoint, inclua responses de exemplo cobrindo:

- **Sucesso** (200/201): response body completo
- **Validacao** (400/422): parametros invalidos, campos ausentes
- **Nao encontrado** (404): cada entidade que pode nao existir
- **Regra de negocio** (422): condicoes de negocio nao atendidas
- **Erro interno** (500): falha inesperada

Cada response de exemplo deve incluir: `name`, `originalRequest`, `status`, `code`, `header`, `body`.

### Validacao

Apos editar, valide o JSON:

```bash
python3 -m json.tool postman/<collection>.json > /dev/null
```

A Fase 2 so esta completa quando o JSON e valido.

## Fase 3 — Criar Testes de Integracao

### Localizacao

Crie o arquivo de teste no mesmo pacote do modulo:

```
internal/features/<modulo>/<nome_descritivo>_integration_test.go
```

Usar `package <modulo>_test` (teste externo).

### Padrao obrigatorio

1. **Skip em modo short**:
   ```go
   if testing.Short() {
       t.Skip("skipping integration test in short mode")
   }
   ```

2. **Mock server para providers externos** (Pomelo, AstroPay):
   ```go
   mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
       w.Header().Set("Content-Type", "application/json")
       if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "oauth/token") {
           w.WriteHeader(http.StatusOK)
           _, _ = w.Write([]byte(`{"access_token":"mock-token","token_type":"Bearer","expires_in":3600}`))
           return
       }
       w.WriteHeader(http.StatusNotFound)
   }))
   defer mockServer.Close()
   t.Setenv("APP_PROVIDERS_POMELO_URL", mockServer.URL+"/")
   ```

3. **Setup de infraestrutura** com testcontainers:
   ```go
   ctx := context.Background()
   setup := integration_tests.SetupIntegrationTests(t, ctx)
   defer setup.Postgres.Terminate(ctx)
   defer setup.Redis.Terminate(ctx)
   defer setup.LocalStack.Terminate(ctx)
   ```

4. **Dados de teste via SQL** direto no `setup.DatabaseConnection`:
   ```go
   err := setup.DatabaseConnection.Exec(`INSERT INTO ...`, args...).Error
   require.NoError(t, err, "should create test entity")
   ```

5. **Execucao de requests** com `httptest.NewRecorder`:
   ```go
   req, err := http.NewRequest(http.MethodGet, url, nil)
   require.NoError(t, err)
   req.Header.Set("Organization-Id", testOrgID)
   req.Header.Set("Card-Type", "national")

   recorder := httptest.NewRecorder()
   setup.Router.ServeHTTP(recorder, req)

   assert.Equal(t, http.StatusOK, recorder.Code)
   ```

6. **Validacao de response body** com structs tipadas:
   ```go
   var response struct {
       Data struct { /* campos */ } `json:"data"`
   }
   err = json.Unmarshal(recorder.Body.Bytes(), &response)
   require.NoError(t, err)
   ```

7. **Validacao de error body**:
   ```go
   var errResponse struct {
       Error struct {
           Code    string `json:"code"`
           Message string `json:"message"`
       } `json:"error"`
   }
   err = json.Unmarshal(recorder.Body.Bytes(), &errResponse)
   require.NoError(t, err)
   assert.Equal(t, "EXPECTED_ERROR_CODE", errResponse.Error.Code)
   ```

### Cenarios obrigatorios

Cada teste de integracao DEVE cobrir no minimo:

| Cenario | Status esperado |
|---------|-----------------|
| Sucesso (happy path) | 200/201 |
| Entidade nao encontrada (para cada path param) | 404 |
| Path param com formato invalido (ex: UUID invalido) | 404 |
| Violacao de regra de negocio (se aplicavel) | 422 |
| Entidade nao pertence ao usuario (ownership check) | 404 |
| Header `Organization-Id` ausente | 400 |
| Header `Card-Type` ausente (se rota exige) | 400 |

### Nomenclatura de subtests

Usar padrao GIVEN/WHEN/THEN em ingles:

```go
t.Run("GIVEN a valid customer and GENERATED statement WHEN requesting PDF URL THEN returns 200 with presigned URL", func(t *testing.T) {
```

### Dependencias externas (S3, SQS)

- Se o endpoint usa S3: o `config_test.yaml` ja tem configuracao de storage com LocalStack. Pode criar clients S3 auxiliares para upload/verificacao usando `setup.Config.Storage.Endpoint`.
- Se o endpoint usa SQS: usar `integration_tests.NewTestSQSClient` e `integration_tests.CreateTestQueue`.

### Validacao

Apos implementar, execute:

```bash
go test -v -run <NomeDaFuncaoDeTeste> ./internal/features/<modulo>/ -timeout 300s
```

A Fase 3 so esta completa quando todos os testes passam.

## Checklist final

- [ ] Build compila sem erros (`go build ./...`)
- [ ] Collection Postman e JSON valido
- [ ] Todos os testes de integracao passam
- [ ] Testes existentes nao quebraram (executar todos os testes do modulo)
- [ ] Error codes novos adicionados em `shared/errors.go` e `contracts/errors.go`
- [ ] DI wired corretamente em `fx.go` e `module.go`
- [ ] Rota registrada em `module.go` com middlewares corretos
- [ ] Telemetria (spans e logs estruturados) em todas as operacoes