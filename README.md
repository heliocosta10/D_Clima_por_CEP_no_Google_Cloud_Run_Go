# Clima por CEP — Go e Google Cloud Run

Este projeto recebe um CEP, identifica a cidade pelo ViaCEP e consulta a temperatura atual utilizando a WeatherAPI. A resposta apresenta a temperatura em Celsius, Fahrenheit e Kelvin.

Desenvolvi esta aplicação em Go, utilizando uma estrutura separada por responsabilidades, testes automatizados e suporte para execução com Docker e publicação no Google Cloud Run.

O projeto também conta com um endpoint de health check e gerenciamento seguro da chave da WeatherAPI por meio do Google Secret Manager.

## Tecnologias

- Go 1.25+
- ViaCEP
- WeatherAPI
- Docker e Docker Compose
- Google Cloud Run
- Google Secret Manager
- Testes automatizados com `testing` e `httptest`
- PowerShell

## Como funciona

1. A API recebe um CEP por meio de uma requisição `POST /`.
2. Valida se o CEP contém exatamente oito números.
3. Consulta o ViaCEP para localizar cidade e estado.
4. Consulta a WeatherAPI utilizando a localização encontrada.
5. Converte a temperatura para Fahrenheit e Kelvin.
6. Retorna as três temperaturas no formato definido no desafio.

## Resposta de sucesso

**Método:** `POST`

**Endpoint:** `/`

Requisição:

```json
{
  "cep": "01001000"
}
```

Resposta `200 OK`:

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

Os valores acima são apenas um exemplo de formato. A temperatura real depende da consulta feita à WeatherAPI.

## Tratamento de erros

| Situação | HTTP | Mensagem |
|---|---:|---|
| CEP com formato inválido | 422 | `invalid zipcode` |
| CEP não encontrado | 404 | `can not find zipcode` |
| Falha em serviço externo | 502 | `weather service unavailable` |

## Estrutura do projeto

```text
.
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── clients/
│   │   ├── errors.go
│   │   ├── viacep.go
│   │   └── weatherapi.go
│   ├── handlers/
│   │   ├── weather_handler.go
│   │   └── weather_handler_test.go
│   ├── models/
│   │   └── weather.go
│   └── services/
│       ├── errors.go
│       ├── weather_service.go
│       └── weather_service_test.go
├── .dockerignore
├── .env.example
├── .gcloudignore
├── .gitignore
├── Dockerfile
├── docker-compose.yaml
├── go.mod
└── README.md
```

## Pré-requisitos

- Go 1.25 ou superior
- Docker Desktop
- Conta na [WeatherAPI](https://www.weatherapi.com/)
- Google Cloud CLI (para realizar o deploy)

## Configuração da chave

Crie uma conta na WeatherAPI e obtenha sua chave de acesso.

A aplicação utiliza a variável de ambiente `WEATHER_API_KEY`.

No PowerShell, dentro da pasta do projeto:

```powershell
$env:WEATHER_API_KEY="SUA_CHAVE_AQUI"
```

**Importante:** a aplicação utiliza `os.Getenv()` para acessar a variável de ambiente. O arquivo `.env` não é carregado automaticamente pelo Go.

O arquivo `.env` está no `.gitignore` e não deve ser publicado no GitHub.

Nunca compartilhe sua chave de API publicamente.

## Executando localmente

Configure a chave:

```powershell
$env:WEATHER_API_KEY="SUA_CHAVE_AQUI"
```

Execute a aplicação:

```powershell
go run ./cmd/server
```

A API ficará disponível em:

`http://localhost:8080`

## Testando a API no PowerShell

### 1. CEP válido

```powershell
$body = @{ cep = "01001000" } | ConvertTo-Json

Invoke-RestMethod `
  -Method Post `
  -Uri "http://localhost:8080/" `
  -ContentType "application/json" `
  -Body $body
```

### 2. CEP com formato inválido

```powershell
$body = @{ cep = "ABCDE123" } | ConvertTo-Json

try {
    Invoke-RestMethod -Method Post `
      -Uri "http://localhost:8080/" `
      -ContentType "application/json" `
      -Body $body
} catch {
    $_.Exception.Response.StatusCode.value__
    $_.ErrorDetails.Message
}
```

Resultado esperado: `422`.

Mensagem:

```json
{
  "message": "invalid zipcode"
}
```

### 3. CEP inexistente

```powershell
$body = @{ cep = "99999999" } | ConvertTo-Json

try {
    Invoke-RestMethod -Method Post `
      -Uri "http://localhost:8080/" `
      -ContentType "application/json" `
      -Body $body
} catch {
    $_.Exception.Response.StatusCode.value__
    $_.ErrorDetails.Message
}
```

Resultado esperado: `404`.

Mensagem:

```json
{
  "message": "can not find zipcode"
}
```

### 4. Health Check

O endpoint `/health` permite verificar se a aplicação está respondendo.

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health"
```

## Executando os testes automatizados

Para executar todos os testes:

```powershell
go test ./...
```

Para executar com detalhes:

```powershell
go test ./... -v
```

Para verificar a compilação:

```powershell
go build ./...
```

Os testes cobrem a validação do CEP, as conversões de temperatura e os principais cenários de resposta HTTP.

## Executando com Docker

Configure a chave:

```powershell
$env:WEATHER_API_KEY="SUA_CHAVE_AQUI"
```

Construa e inicie os containers:

```powershell
docker compose up -d --build
```

Confira os containers:

```powershell
docker compose ps
```

Consulte os logs:

```powershell
docker compose logs -f clima-api
```

Para parar e remover os containers:

```powershell
docker compose down
```

**Observação:** se a chave possuir caracteres especiais, como `$`, configure a variável de ambiente no PowerShell antes de executar o Docker Compose, para evitar problemas de interpolação da chave.

## Deploy no Google Cloud Run

A aplicação foi publicada no Google Cloud Run, utilizando o Google Secret Manager para armazenar a chave da WeatherAPI com segurança.

### Informações da implantação

- Projeto Google Cloud: `jfinanciaspessoais`
- Serviço: `clima-por-cep`
- Região: `southamerica-east1`
- Service Account: `clima-por-cep-runtime`
- Secret: `WEATHER_API_KEY`
- Versão do secret utilizada: `latest`

### Atualizando a chave no Secret Manager

Para adicionar uma nova versão da chave:

```powershell
gcloud secrets versions add WEATHER_API_KEY `
  --project jfinanciaspessoais `
  --data-file=-
```

Cole a chave quando o terminal solicitar e finalize com `Ctrl + Z` e Enter.

### Publicando no Cloud Run

```powershell
gcloud run deploy clima-por-cep `
  --source . `
  --project jfinanciaspessoais `
  --region southamerica-east1 `
  --service-account clima-por-cep-runtime@jfinanciaspessoais.iam.gserviceaccount.com `
  --set-secrets WEATHER_API_KEY=WEATHER_API_KEY:latest `
  --allow-unauthenticated `
  --port 8080
```

O Cloud Run disponibiliza a variável de ambiente `PORT` para definir a porta da aplicação.

A chave da WeatherAPI é disponibilizada ao serviço por meio do Secret Manager, sem necessidade de incluí-la no código ou na imagem Docker.

### URL pública

**API em produção:**

https://clima-por-cep-386548003570.southamerica-east1.run.app/

**Endpoint principal:**

`POST /`

**Health Check:**

`GET /health`

**Importante sobre o HTTP 405:**

Ao acessar diretamente a URL principal pelo navegador, poderá aparecer a mensagem `405 Method Not Allowed`.

Isso acontece porque o navegador realiza uma requisição `GET` automaticamente, enquanto o endpoint principal da aplicação aceita requisições `POST`, com o CEP enviado no corpo da requisição em formato JSON.

Esse comportamento é esperado e não representa um erro no funcionamento da API.

Para consultar o clima, utilize o PowerShell, Postman ou outra ferramenta que permita enviar requisições HTTP POST.

### Exemplo de consulta em produção

```powershell
$body = @{ cep = "01001000" } | ConvertTo-Json

Invoke-RestMethod `
  -Method Post `
  -Uri "https://clima-por-cep-386548003570.southamerica-east1.run.app/" `
  -ContentType "application/json" `
  -Body $body
```

A resposta retorna as temperaturas em Celsius, Fahrenheit e Kelvin.

Para verificar a disponibilidade da aplicação, utilize o endpoint:

`GET /health`

Ele também pode ser acessado diretamente pelo navegador.

## Testes realizados em produção

Após o deploy, executei os testes diretamente na URL pública do Google Cloud Run.

| Cenário | Resultado esperado | Resultado obtido |
|---|---:|---|
| CEP válido `01001000` | 200 | 200 OK |
| CEP inválido `ABCDE123` | 422 | 422 OK |
| CEP inexistente `99999999` | 404 | 404 OK |

### Respostas de erro confirmadas

**CEP inválido:**

```json
{
  "message": "invalid zipcode"
}
```

**CEP inexistente:**

```json
{
  "message": "can not find zipcode"
}
```

O CEP válido retornou corretamente as três temperaturas:

- Celsius
- Fahrenheit
- Kelvin

Todos os cenários de validação em produção foram aprovados.

## Fórmulas utilizadas

Conversão de Celsius para Fahrenheit:

`F = C × 1.8 + 32`

Conversão de Celsius para Kelvin:

`K = C + 273.15`

As temperaturas são arredondadas para duas casas decimais.

## Considerações finais

Com este projeto, pratiquei o desenvolvimento de APIs REST utilizando Go, integração com serviços externos, tratamento de erros, testes automatizados e containerização com Docker.

Também trabalhei com publicação de aplicações na nuvem utilizando Google Cloud Run e gerenciamento de credenciais com Google Secret Manager.

O projeto foi compilado, testado e publicado com sucesso, com os cenários de CEP válido, inválido e inexistente devidamente validados em produção.