# Glossário — Linguagem Ubíqua

Todo termo de negócio usado em specs e código tem **uma** definição aqui e **um** nome.
Mesmo conceito = mesmo nome em spec, código, testes e doc.

| Termo                 | Definição                                                                 | Nome no código |
|-----------------------|---------------------------------------------------------------------------|----------------|
| Cliente (Customer)    | Pessoa física titular de um ou mais cartões em uma organização.           | `Customer`     |
| Organização           | Tenant emissor; isola dados via header `Organization-Id`.                 | `OrganizationID` |
| Linha de crédito      | Limite de crédito concedido a um cliente.                                 | `CreditLine`   |
| Limite disponível     | Limite total menos o utilizado; valor que o cliente ainda pode gastar.    | `AvailableLimit` |
| Fatura (Statement)    | Consolidação periódica de transações a serem pagas pelo cliente.          | `Statement`    |
| Relacionamento        | Meses de relacionamento do cliente; base do bônus de fidelidade.          | `LoyaltyMonths`|
| Cashback              | Fração do valor de uma compra devolvida ao cliente pelo programa de fidelidade. | `Cashback` |
| Tier                  | Nível do cliente no programa (`standard`/`gold`/`black`); define o multiplicador de cashback. | `Tier` |
| Categoria (de compra) | Tipo de estabelecimento da compra; define o percentual base de cashback.  | `Category`     |
| Teto mensal de cashback | Limite de `R$ 100,00` de cashback que um cliente pode acumular por mês.  | `MonthlyCashbackCap` |
| Triagem antifraude    | Avaliação de risco de uma transação que resulta em aprovar, revisar ou recusar. | `FraudScreening` |
| Decisão de triagem    | Resultado da triagem antifraude: `APPROVED`, `REVIEW` ou `DENIED`.        | `Decision`     |
| Velocidade            | Número de transações do cliente na última hora; sinal de risco por frequência. | `TransactionsLastHour` |
| Blacklist de comerciante | Lista de comerciantes vetados; transação com comerciante listado é recusada. | `MerchantBlacklisted` |

_Adicione novos termos conforme as specs de domínio crescem. Entradas detalhadas (atributos,
invariantes) vivem em arquivos próprios em `specs/domain/<entidade>.spec.md`._
