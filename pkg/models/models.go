package models

import "time"

type ErrorBudget struct {
	WorkloadID      string    `json:"workload_id"`
	WorkloadName    string    `json:"workload_name"`
	ErrorBudget     float64   `json:"error_budget"`
	BudgetConsumed  float64   `json:"budget_consumed"`
	BudgetRemaining float64   `json:"budget_remaining"`
	SLO             float64   `json:"slo"`
	Timestamp       time.Time `json:"timestamp"`
	Period          string    `json:"period"` // "7d", "30d", etc.
}

type NewRelicWorkload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type NewRelicErrorBudgetResponse struct {
	Data struct {
		Actor struct {
			Account struct {
				Workload struct {
					SLI struct {
						ErrorBudget struct {
							Consumed  float64 `json:"consumed"`
							Remaining float64 `json:"remaining"`
							Total     float64 `json:"total"`
						} `json:"errorBudget"`
					} `json:"sli"`
				} `json:"workload"`
			} `json:"account"`
		} `json:"actor"`
	} `json:"data"`
}

type APIRequest struct {
	ErrorBudgets []ErrorBudget `json:"error_budgets"`
}

type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}
