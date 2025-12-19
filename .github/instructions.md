# Error Budget Monitor Project

Este projeto é um monitor de error budget para workloads do New Relic, desenvolvido em Go com estrutura similar a um cronjob.

## Funcionalidades
- Consulta error budget de workloads no New Relic
- Salva dados em banco de dados via API
- Execução agendada (cron-like)
- Configuração flexível via variáveis de ambiente

## Estrutura do Projeto
- `/cmd` - Aplicação principal
- `/internal` - Código interno da aplicação
- `/pkg` - Pacotes reutilizáveis
- `/config` - Arquivos de configuração
- `/scripts` - Scripts de build e deploy

## Tecnologias
- Go 1.21+
- New Relic API
- Cron scheduler
- Database integration (PostgreSQL/MySQL)