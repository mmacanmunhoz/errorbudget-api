# Error Budget Monitor

Um monitor de error budget para workloads do New Relic, desenvolvido em Go com estrutura similar a um cronjob. A aplicação coleta dados de error budget do New Relic em intervalos configuráveis e salva os dados em um banco de dados através de uma API.

## 📋 Funcionalidades

- Consulta error budget de workloads no New Relic via GraphQL API
- Salva dados em banco de dados via API REST
- Execução agendada configurável (cron-like)
- Configuração flexível via variáveis de ambiente
- Graceful shutdown
- Logging estruturado

## 🏗️ Estrutura do Projeto

```
error-budget/
├── cmd/monitor/           # Aplicação principal
│   └── main.go
├── internal/              # Código interno da aplicação
│   ├── config/           # Configuração da aplicação
│   ├── database/         # Cliente para API do banco
│   ├── newrelic/         # Cliente do New Relic
│   └── scheduler/        # Scheduler/cronjob
├── pkg/models/           # Modelos de dados compartilhados
├── .env.example          # Exemplo de variáveis de ambiente
└── README.md           # Esta documentação
```

## 🚀 Instalação e Configuração

### Pré-requisitos

- Go 1.21+
- Docker (opcional)
- Acesso à API do New Relic
- API para salvamento em banco de dados

### 1. Clonar o repositório

```bash
git clone <repository-url>
cd error-budget
```

### 2. Configurar variáveis de ambiente

Copie o arquivo de exemplo e configure suas variáveis:

```bash
cp .env.example .env
```

Edite o arquivo `.env` com suas configurações:

```bash
# New Relic Configuration
NEWRELIC_API_KEY=your_newrelic_api_key_here
NEWRELIC_ACCOUNT_ID=your_account_id_here
NEWRELIC_BASE_URL=https://api.newrelic.com

# Database API Configuration
DATABASE_API_ENDPOINT=https://your-api.com/api/error-budgets
DATABASE_API_KEY=your_database_api_key_here
DATABASE_TIMEOUT=30s

# Scheduler Configuration
SCHEDULER_INTERVAL=5m
SCHEDULER_CRON=*/5 * * * *

# API Configuration
PORT=8080
READ_TIMEOUT=10s
WRITE_TIMEOUT=10s
```

## ⚙️ Configuração

### Variáveis de Ambiente

| Variável | Descrição | Padrão |
|----------|-----------|--------|
| `NEWRELIC_API_KEY` | API Key do New Relic | - |
| `NEWRELIC_ACCOUNT_ID` | ID da conta do New Relic | - |
| `NEWRELIC_BASE_URL` | URL base da API do New Relic | `https://api.newrelic.com` |
| `DATABASE_API_ENDPOINT` | Endpoint da API do banco | - |
| `DATABASE_API_KEY` | Chave de acesso à API do banco | - |
| `DATABASE_TIMEOUT` | Timeout para requisições da API | `30s` |
| `SCHEDULER_INTERVAL` | Intervalo entre execuções | `5m` |
| `SCHEDULER_CRON` | Expressão cron (alternativa ao intervalo) | `*/5 * * * *` |
| `PORT` | Porta para healthcheck (futuro) | `8080` |
| `READ_TIMEOUT` | Timeout de leitura HTTP | `10s` |
| `WRITE_TIMEOUT` | Timeout de escrita HTTP | `10s` |

### Intervalos Suportados

O scheduler suporta configuração via intervalo simples ou expressão cron:

- **Intervalo**: `1m`, `5m`, `1h`, `30s`, etc.
- **Cron**: `*/5 * * * *` (a cada 5 minutos), `0 */1 * * *` (a cada hora), etc.

## 📊 Estrutura dos Dados

### Error Budget Model

```json
{
  "workload_id": "string",
  "workload_name": "string", 
  "error_budget": 99.9,
  "budget_consumed": 0.1,
  "budget_remaining": 99.8,
  "slo": 99.9,
  "timestamp": "2023-12-19T10:30:00Z",
  "period": "7d"
}
```

### API Request Format

```json
{
  "error_budgets": [
    {
      "workload_id": "...",
      "workload_name": "...",
      ...
    }
  ]
}
```

## 🛠️ Desenvolvimento

### Comandos Disponíveis

### Adicionando Novas Funcionalidades

1. **Novo Cliente**: Adicione em `internal/`
2. **Novos Modelos**: Adicione em `pkg/models/`
3. **Configurações**: Modifique `internal/config/config.go`
4. **Testes**: Adicione em arquivos `*_test.go`


## 📝 Logs

A aplicação gera logs estruturados com as seguintes informações:

- Início/parada do scheduler
- Resultados das coletas do New Relic
- Sucesso/erro no salvamento dos dados
- Estatísticas de performance
- Erros detalhados com contexto

## 🚨 Monitoramento

### Health Check

A aplicação pode ser configurada para expor um endpoint de health check na porta configurada (futuro).


## 🔧 Troubleshooting

### Problemas Comuns

1. **Erro de autenticação New Relic**
   - Verifique se `NEWRELIC_API_KEY` está correto
   - Confirme se a API Key tem permissões adequadas

2. **Erro na API do banco**
   - Verifique conectividade com `DATABASE_API_ENDPOINT`
   - Confirme se `DATABASE_API_KEY` está válida

3. **Scheduler não executa**
   - Verifique formato do `SCHEDULER_INTERVAL`
   - Confirme se não há errors na inicialização

### Debug

Para executar em modo debug:

```bash
# Com logs detalhados
LOG_LEVEL=debug make run

# Com profiling (futuro)
go run -race ./cmd/monitor
```

```
CRON_SCHEDULE="30s" NEWRELIC_ACCOUNT_ID="" NEWRELIC_API_KEY="" ./bin/error-budget-monitor
```

---