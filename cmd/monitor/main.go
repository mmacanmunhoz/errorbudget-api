package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"error-budget-monitor/internal/config"
	"error-budget-monitor/internal/database"
	"error-budget-monitor/internal/newrelic"
	"error-budget-monitor/internal/scheduler"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar configuração: %v", err)
	}

	if err := validateConfig(cfg); err != nil {
		log.Fatalf("Configuração inválida: %v", err)
	}

	newRelicClient := newrelic.NewClient(&cfg.NewRelic)
	dbClient := database.NewClient(&cfg.Database)

	log.Println("Testando conectividade com APIs...")
	if cfg.Database.APIEndpoint != "" {
		if err := dbClient.TestConnection(); err != nil {
			log.Printf("Aviso: Erro ao testar API do banco: %v", err)
		}
	}

	// Inicializar scheduler
	sched := scheduler.NewScheduler(&cfg.Scheduler, newRelicClient, dbClient)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	// Iniciar scheduler
	if err := sched.Start(ctx); err != nil {
		log.Fatalf("Erro ao iniciar scheduler: %v", err)
	}

	log.Println("Error Budget Monitor iniciado com sucesso")
	log.Println("Pressione Ctrl+C para parar...")

	<-signalChan
	log.Println("Sinal de parada recebido, iniciando shutdown graceful...")

	// Parar scheduler
	sched.Stop()

	log.Println("Shutdown concluído")
}

func validateConfig(cfg *config.Config) error {
	if cfg.NewRelic.APIKey == "" {
		return fmt.Errorf("NEWRELIC_API_KEY é obrigatório")
	}

	if cfg.NewRelic.AccountID == "" {
		return fmt.Errorf("NEWRELIC_ACCOUNT_ID é obrigatório")
	}

	if cfg.Database.APIEndpoint == "" {
		log.Println("DATABASE_API_ENDPOINT não configurado")
	}

	return nil
}
