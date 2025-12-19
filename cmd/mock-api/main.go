package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"error-budget-monitor/pkg/models"
)

// Mock server para simular a API que salva no banco
func main() {
	port := ":8081"

	http.HandleFunc("/api/error-budgets", handleErrorBudgets)
	http.HandleFunc("/health", handleHealth)

	log.Printf("Mock API server rodando na porta %s", port)
	log.Printf("POST /api/error-budgets - Recebe error budgets")
	log.Printf("GET /health - Health check")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}

func handleErrorBudgets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var request models.APIRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Erro ao decodificar JSON: %v", err)
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	log.Printf("Recebidos %d error budgets:", len(request.ErrorBudgets))
	for i, eb := range request.ErrorBudgets {
		log.Printf("  [%d] Workload: %s (ID: %s)", i+1, eb.WorkloadName, eb.WorkloadID)
		log.Printf("      Budget: %.2f%%, Consumido: %.2f%%, Restante: %.2f%%",
			eb.ErrorBudget, eb.BudgetConsumed, eb.BudgetRemaining)
	}

	time.Sleep(100 * time.Millisecond)

	response := models.APIResponse{
		Success: true,
		Message: "Error budgets salvos com sucesso no banco mock",
		Count:   len(request.ErrorBudgets),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

	log.Printf("Respondido com sucesso")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   "mock-database-api",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
