package scheduler

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"error-budget-monitor/internal/config"
	"error-budget-monitor/internal/database"
	"error-budget-monitor/internal/newrelic"
)

type Scheduler struct {
	config         *config.SchedulerConfig
	newRelicClient *newrelic.Client
	dbClient       *database.Client
	ticker         *time.Ticker
	stopCh         chan struct{}
	wg             sync.WaitGroup
	running        bool
	mu             sync.RWMutex
}

func NewScheduler(cfg *config.SchedulerConfig, nrClient *newrelic.Client, dbClient *database.Client) *Scheduler {
	return &Scheduler{
		config:         cfg,
		newRelicClient: nrClient,
		dbClient:       dbClient,
		stopCh:         make(chan struct{}),
	}
}

func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("scheduler já está executando")
	}

	s.ticker = time.NewTicker(s.config.Interval)
	s.running = true

	s.wg.Add(1)
	go s.run(ctx)

	log.Printf("Scheduler iniciado com intervalo de %v", s.config.Interval)
	return nil
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	close(s.stopCh)
	s.ticker.Stop()
	s.running = false

	s.wg.Wait()
	log.Println("Scheduler parado")
}

func (s *Scheduler) run(ctx context.Context) {
	defer s.wg.Done()

	if err := s.executeJob(); err != nil {
		log.Printf("Erro na execução inicial do job: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Contexto cancelado, parando scheduler")
			return
		case <-s.stopCh:
			log.Println("Stop signal recebido")
			return
		case <-s.ticker.C:
			if err := s.executeJob(); err != nil {
				log.Printf("Erro na execução do job: %v", err)
			}
		}
	}
}

func (s *Scheduler) executeJob() error {
	start := time.Now()
	log.Println("Iniciando coleta")

	errorBudgets, err := s.newRelicClient.GetAllErrorBudgets("7d")

	if err != nil {
		return fmt.Errorf("erro ao buscar error budgets: %w", err)
	}

	if len(errorBudgets) == 0 {
		log.Println("Nenhum error budget encontrado")
		return nil
	}

	log.Printf("Encontrados %d error budgets:", len(errorBudgets))
	log.Println("" + strings.Repeat("=", 80))

	for i, eb := range errorBudgets {
		log.Printf("[%d] Workload: %s (ID: %s)", i+1, eb.WorkloadName, eb.WorkloadID)
		log.Printf("     Error Budget Disponível: %.2f%%", eb.ErrorBudget)
		log.Printf("     Budget Consumido: %.2f%%", eb.BudgetConsumed)
		log.Printf("     Budget Restante: %.2f%%", eb.BudgetRemaining)
		log.Printf("     SLO Target: %.2f%%", eb.SLO)
		log.Printf("     Período: %s", eb.Period)
		log.Printf("     Timestamp: %s", eb.Timestamp.Format("2006-01-02 15:04:05"))

		if eb.BudgetConsumed > 80 {
			log.Printf("    STATUS: CRÍTICO - Budget quase esgotado!")
		} else if eb.BudgetConsumed > 60 {
			log.Printf("    STATUS: ATENÇÃO - Budget em nível alto")
		} else {
			log.Printf("    STATUS: OK - Budget em nível saudável")
		}
		log.Println("    " + strings.Repeat("-", 60))
	}
	log.Println("" + strings.Repeat("=", 80))

	if s.dbClient.GetEndpoint() != "" {
		log.Printf("Salvando %d error budgets via API...", len(errorBudgets))
		if err := s.dbClient.SaveErrorBudgets(errorBudgets); err != nil {
			log.Printf("Erro ao salvar error budgets: %v", err)

		} else {
			log.Printf("Dados salvos com sucesso via API")
		}
	} else {
		log.Printf("Modo 'somente logs' - dados não salvos (API não configurada)")
	}

	duration := time.Since(start)
	log.Printf("Job executado com sucesso em %v", duration)
	log.Printf("Total processado: %d workloads", len(errorBudgets))
	log.Println("Próxima execução em:", s.config.Interval)

	return nil
}

func (s *Scheduler) ExecuteNow() error {
	log.Println("Executando job manualmente...")
	return s.executeJob()
}

func (s *Scheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

func (s *Scheduler) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return map[string]interface{}{
		"running":  s.running,
		"interval": s.config.Interval.String(),
	}
}
