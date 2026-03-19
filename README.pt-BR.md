# lab-datadog-dashboard

[![project](https://img.shields.io/badge/github-psaraiva%2Flab--datadog--dashboard-blue)](https://github.com/psaraiva/lab-datadog-dashboard)
[![License: CC BY-NC-ND 4.0](https://img.shields.io/badge/License-CC_BY--NC--ND_4.0-lightgrey.svg)](https://creativecommons.org/licenses/by-nc-nd/4.0/)

[![Go Report Card](https://goreportcard.com/badge/github.com/psaraiva/lab-datadog-dashboard?style=flat)](https://goreportcard.com/report/github.com/psaraiva/lab-datadog-dashboard)
[![codecov](https://codecov.io/gh/psaraiva/lab-datadog-dashboard/branch/main/graph/badge.svg)](https://codecov.io/gh/psaraiva/lab-datadog-dashboard)

[![Language: English](https://img.shields.io/badge/Idioma-English-blue?style=flat-square)](./README.md)

Aplicação lab em Go para explorar **observabilidade com Datadog** — rastreamento distribuído (APM), métricas StatsD e logging estruturado — usando um serviço backend simulado com injeção de falhas controlável.

## Visão Geral

A aplicação expõe uma pequena API HTTP construída com [Fiber](https://gofiber.io/). A cada requisição, simula uma chamada a um serviço externo e emite traces e métricas para um Datadog Agent. Um mecanismo de sabotagem permite forçar status codes HTTP específicos para testar alertas e dashboards.

```
Client → GET /api/external
              │
              ├─ DelayMiddleware (delay aleatório de 50–900 ms)
              ├─ MetricsMiddleware (registra contagem + latência)
              └─ CallExternal handler
                    └─ sabotage.State → resolve o status code
                          ├─ 200  → delay de 20–1499 ms
                          ├─ 400  → delay de 1000–2999 ms
                          └─ 500  → delay de 3000–6999 ms
```

## Funcionalidades

- **APM Tracing** — spans pai/filho com tags de serviço, ambiente e versão
- **Métricas StatsD** — contagem de requisições e histogramas de latência sob o namespace `golab.*`
- **Logging Estruturado** — logs JSON com `dd.trace_id` e `dd.span_id` para correlação log-trace
- **Modo Sabotagem** — força respostas `200 / 400 / 500` para simular falhas
- **Docker Compose** — app + Datadog Agent configurados e integrados por padrão

## Requisitos

- Go 1.25+
- Docker & Docker Compose
- `jq` (opcional, para saída formatada nos endpoints)
- Uma conta Datadog com uma API key válida

## Como Começar

### Executar localmente (sem Docker)

```bash
make deps   # go mod tidy
make run    # go run ./cmd/
```

### Executar com Docker Compose

```bash
make up     # docker-compose up --build -d
make logs   # acompanhar logs da aplicação
make down   # parar e remover containers
```

## Configuração

A configuração é carregada do arquivo `config.yaml` e pode ser sobrescrita por variáveis de ambiente.

| Chave YAML      | Variável de ambiente | Padrão                 | Descrição                               |
|-----------------|----------------------|------------------------|-----------------------------------------|
| `server.port`   | `SERVER_PORT`        | `3000`                 | Porta HTTP de escuta                    |
| `dd.agent.addr` | `DD_AGENT_ADDR`      | `localhost:8125`       | Agente StatsD do Datadog (UDP)          |
| `dd.apm.addr`   | `DD_APM_ADDR`        | `localhost:8126`       | Agente APM do Datadog (TCP)             |
| `app.env`       | `APP_ENV`            | `development`          | Tag de ambiente para traces e métricas  |
| `dd.api.key`    | `DD_API_KEY`         | `YOUR_DATADOG_API_KEY` | **API key do Datadog** _(obrigatória)_  |

> **Importante:** `DD_API_KEY` deve ser definida antes de executar a aplicação. Substitua `YOUR_DATADOG_API_KEY` pela sua chave real no arquivo correspondente ao modo de execução:
>
> - **Local (`config.yaml`):** edite o campo `dd.api.key` diretamente.
> - **Docker Compose (`docker-compose.yml`):** edite o valor de `DD_API_KEY` no serviço `datadog-agent`.
>
> O Datadog Agent utiliza essa chave para autenticar e encaminhar métricas, traces e logs para a sua conta.

O Docker Compose define automaticamente `DD_AGENT_ADDR=datadog-agent:8125` e `DD_APM_ADDR=datadog-agent:8126`.

## Endpoints

| Método | Caminho          | Descrição                                               |
|--------|------------------|---------------------------------------------------------|
| GET    | `/health`        | Health check                                            |
| GET    | `/api/external`  | Chamada simulada a uma API externa                      |
| POST   | `/sabotage?code` | Força um status code (`0`=resetar, `200`, `400`, `500`) |

### Exemplos de uso

```bash
# Health check
curl http://localhost:3000/health

# Chamada à API externa
curl http://localhost:3000/api/external

# Forçar erros 500
curl -X POST "http://localhost:3000/sabotage?code=500"

# Resetar para comportamento aleatório
curl -X POST "http://localhost:3000/sabotage?code=0"
```

Distribuição aleatória padrão: **70% 200**, **20% 400**, **10% 500**.

## Template de Dashboard Datadog

O arquivo [`dashboard/datadog_dashboard.json`](dashboard/datadog_dashboard.json) contém um template de dashboard pronto para importar, intitulado **"Go Lab — API Metrics"**, com painéis para contagem de requisições HTTP por status code e métricas de chamadas à API externa.

**Como importar na UI do Datadog:**

1. Acesse [app.datadoghq.com](https://app.datadoghq.com)
2. Vá em **Dashboards → New Dashboard**
3. Clique no **ícone de engrenagem (⚙)** no canto superior direito e selecione **Import dashboard JSON**
4. Cole ou faça upload do conteúdo de `dashboard/datadog_dashboard.json`
5. Clique em **Yes, Replace** para confirmar

> **Observação:** certifique-se de que a aplicação está rodando e enviando métricas antes de abrir o dashboard, caso contrário os painéis não exibirão dados. Execute `make load` para gerar um primeiro lote de métricas.

---

## REST Client (VS Code)

O arquivo [`.cli_rest/app.http`](.cli_rest/app.http) contém requisições prontas para uso com a extensão [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) (`humao.rest-client`).

**Instalar a extensão:**

```
ext install humao.rest-client
```

**Como usar:** abra `.cli_rest/app.http` no VS Code e clique em **Send Request** acima de qualquer bloco de requisição.

O arquivo inclui:

| Requisição | Descrição |
|------------|-----------|
| `GET /health` | Health check |
| `GET /api/external` | Chamada à API externa (comportamento aleatório) |
| `POST /sabotage?code=500` | Forçar erros 500 |
| `POST /sabotage?code=400` | Forçar erros 400 |
| `POST /sabotage?code=200` | Forçar respostas 200 |
| `POST /sabotage?code=0` | Resetar para comportamento aleatório |

A URL base é definida como variável no topo do arquivo:

```http
@baseUrl = http://localhost:3000
```

Altere-a uma única vez para apontar para qualquer ambiente sem precisar editar cada requisição individualmente.

---

## Debug com VS Code + Delve

O arquivo [`.vscode/launch.json`](.vscode/launch.json) configura o debugger Go (`dlv`) para o VS Code.

**Requisitos:** instale a [extensão Go](https://marketplace.visualstudio.com/items?itemName=golang.go) para VS Code, que já inclui o `dlv` automaticamente.

**Iniciar uma sessão de debug:**

1. Pressione `F5` ou vá em **Run → Start Debugging**
2. Selecione a configuração **"Debug lab-datadog-dashboard"**

O debugger irá compilar e iniciar `cmd/main.go` com o seguinte ambiente:

| Variável | Valor |
|----------|-------|
| `APP_ENV` | `development` |
| `PORT` | `3000` |
| `DATADOG_ADDR` | `localhost:8125` |
| `APM_ADDR` | `localhost:8126` |

Você pode definir **breakpoints** em qualquer arquivo `.go`, inspecionar variáveis, avançar passo a passo pelo código e avaliar expressões no Debug Console — tudo enquanto o servidor processa requisições HTTP em tempo real.

> **Observação:** certifique-se de que o Datadog Agent está acessível nos endereços configurados, ou inicie-o primeiro com `make up`.

---

## Targets do Makefile

```
Desenvolvimento local
  make deps              Baixa e organiza as dependências Go
  make build             Compila o binário em bin/server
  make run               Executa o servidor localmente
  make test              Roda testes unitários com race detector
  make coverage          Gera relatório de cobertura HTML (coverage.html)

Docker Compose
  make up                Sobe todos os serviços (detached)
  make down              Para e remove os containers
  make logs              Acompanha logs em tempo real da aplicação

Endpoints
  make health            GET /health
  make external          GET /api/external
  make sabotage CODE=500 Força um status code na API externa
  make reset-sabotage    Reseta o sabotage para comportamento aleatório
  make load              Envia 50 requisições para gerar dados de métricas

Utilitários
  make help              Lista todos os targets com suas descrições
```

`BASE_URL` tem como padrão `http://localhost:3000` e pode ser sobrescrita:

```bash
make external BASE_URL=http://staging.example.com
```

## Estrutura do Projeto

```
.
├── cmd/
│   └── main.go                  # Ponto de entrada: tracer, métricas, setup do Fiber
├── internal/
│   ├── config/
│   │   └── config.go            # Carregador de configuração via Viper
│   ├── handlers/
│   │   ├── health.go            # GET /health
│   │   └── external.go          # GET /api/external, POST /sabotage
│   ├── metrics/
│   │   ├── client.go            # Wrapper do cliente StatsD
│   │   └── recorder.go          # Interface de métricas
│   ├── middleware/
│   │   ├── delay.go             # Delay aleatório por requisição (50–900 ms)
│   │   └── metrics.go           # Registro de contagem e latência
│   └── sabotage/
│       └── state.go             # Estado thread-safe de status code forçado
├── config.yaml                  # Configuração padrão
├── docker-compose.yml           # Serviços: App + Datadog Agent
├── Dockerfile                   # Build Go multi-stage
└── Makefile                     # Targets para o fluxo de desenvolvimento
```

## Detalhes de Observabilidade

### Traces

O tracer APM do Datadog cria uma árvore de trace para cada requisição:

```
HTTP GET /api/external          ← span raiz (middleware do Fiber)
  └─ external.api.call          ← span filho (handler CallExternal)
       └─ sabotage.call         ← span neto (serviço externo simulado)
```

Tags dos spans: `http.status_code`, `external.status`, `sabotaged`, `external.latency_ms`.

### Métricas

Todas as métricas são emitidas sob o namespace `golab.` com as tags `env`, `status_code`, `method`, `path` e `service`.

| Métrica                           | Tipo      | Descrição                          |
|-----------------------------------|-----------|------------------------------------|
| `golab.http.request.count`        | Counter   | Total de requisições HTTP          |
| `golab.http.request.latency`      | Histogram | Duração das requisições (ms)       |
| `golab.external.api.request.count`| Counter   | Chamadas à API externa             |

### Logs

Cada requisição emite uma entrada de log JSON estruturado correlacionada com seu trace:

```json
{
  "app": "lab-datadog-dashboard",
  "method": "GET",
  "path": "/api/external",
  "status": 200,
  "duration_ms": 342,
  "dd.trace_id": "7234981234",
  "dd.span_id": "1234567890"
}
```

## Executando os Testes

```bash
make test       # testes unitários com race detector
make coverage   # relatório de cobertura HTML → coverage.html
```

## Licença

Copyright (c) 2026 lab-datadog-dashboard contributors.

Este projeto está licenciado sob **Creative Commons Attribution-NonCommercial-NoDerivatives 4.0 International (CC BY-NC-ND 4.0)**.

Você pode **compartilhar** e utilizar este material — inclusive em demonstrações ao vivo, apresentações, workshops e estudo pessoal — desde que:

- **Crédito** seja dado ao(s) autor(es) original(is) com link para este repositório.
- O uso seja **não comercial**.
- Versões **modificadas** do material **não sejam redistribuídas**.

Consulte o arquivo [`LICENSE`](LICENSE) para os termos completos ou acesse
[creativecommons.org/licenses/by-nc-nd/4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/).
