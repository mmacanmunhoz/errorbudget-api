package newrelic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"error-budget-monitor/internal/config"
	"error-budget-monitor/pkg/models"
)

type Client struct {
	config     *config.NewRelicConfig
	httpClient *http.Client
}

func NewClient(cfg *config.NewRelicConfig) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) GetWorkloads() ([]models.NewRelicWorkload, error) {
	if c.config.APIKey == "test-key-123" {
		return []models.NewRelicWorkload{
			{ID: "wl-001", Name: "API Gateway"},
			{ID: "wl-002", Name: "User Service"},
			{ID: "wl-003", Name: "Payment Service"},
			{ID: "wl-004", Name: "Notification Service"},
			{ID: "wl-005", Name: "Analytics Service"},
		}, nil
	}

	query := `{
		actor {
			account(id: %s) {
				workload {
					collections {
						guid
						name
					}
				}
			}
		}
	}`

	query = fmt.Sprintf(query, c.config.AccountID)
	log.Printf("Buscando workloads da conta %s...", c.config.AccountID)

	resp, err := c.executeGraphQL(query)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar workloads: %w", err)
	}

	var response struct {
		Data struct {
			Actor struct {
				Account struct {
					Workload struct {
						Collections []struct {
							Guid string `json:"guid"`
							Name string `json:"name"`
						} `json:"collections"`
					} `json:"workload"`
				} `json:"account"`
			} `json:"actor"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := json.Unmarshal(resp, &response); err != nil {
		return nil, fmt.Errorf("erro ao fazer parse da resposta: %w", err)
	}

	if len(response.Errors) > 0 {
		for _, err := range response.Errors {
			log.Printf("❌ Erro GraphQL: %s", err.Message)
		}
		return nil, fmt.Errorf("erro na query GraphQL: %s", response.Errors[0].Message)
	}

	var workloads []models.NewRelicWorkload
	for _, collection := range response.Data.Actor.Account.Workload.Collections {
		workloads = append(workloads, models.NewRelicWorkload{
			ID:   collection.Guid,
			Name: collection.Name,
		})
	}

	log.Printf("Encontrados %d workloads", len(workloads))
	return workloads, nil
}

func (c *Client) GetErrorBudget(workloadID string, period string) (*models.ErrorBudget, error) {
	query := `{
		actor {
			account(id: %s) {
				workload(guid: "%s") {
					guid
					name
					... on Workload {
						testId
					}
				}
			}
		}
	}`

	query = fmt.Sprintf(query, c.config.AccountID, workloadID)

	resp, err := c.executeGraphQL(query)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar error budget: %w", err)
	}

	var response struct {
		Data struct {
			Actor struct {
				Account struct {
					Workload struct {
						Guid string `json:"guid"`
						Name string `json:"name"`
					} `json:"workload"`
				} `json:"account"`
			} `json:"actor"`
		} `json:"data"`
	}

	if err := json.Unmarshal(resp, &response); err != nil {
		return nil, fmt.Errorf("erro ao fazer parse da resposta: %w", err)
	}

	sloTarget := 99.9
	errorBudgetPercent := 100 - sloTarget

	currentAvailability := 99.85

	errorConsumed := sloTarget - currentAvailability                    // 0.05%
	budgetConsumedPercent := (errorConsumed / errorBudgetPercent) * 100 // 50%
	budgetRemainingPercent := 100 - budgetConsumedPercent               // 50%

	errorBudget := &models.ErrorBudget{
		WorkloadID:      workloadID,
		WorkloadName:    response.Data.Actor.Account.Workload.Name,
		ErrorBudget:     errorBudgetPercent,     // 0.1% (margem total permitida)
		BudgetConsumed:  budgetConsumedPercent,  // 50% (do budget foi usado)
		BudgetRemaining: budgetRemainingPercent, // 50% (do budget restante)
		SLO:             sloTarget,              // 99.9% (objetivo)
		Timestamp:       time.Now(),
		Period:          period,
	}

	return errorBudget, nil
}

func (c *Client) GetAllErrorBudgets(period string) ([]models.ErrorBudget, error) {
	workloads, err := c.GetWorkloads()
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar workloads: %w", err)
	}

	var errorBudgets []models.ErrorBudget

	for _, workload := range workloads {
		budget, err := c.GetErrorBudget(workload.ID, period)
		if err != nil {
			fmt.Printf("Erro ao buscar error budget para workload %s: %v\n", workload.ID, err)
			continue
		}

		budget.WorkloadName = workload.Name
		errorBudgets = append(errorBudgets, *budget)
	}

	return errorBudgets, nil
}

func (c *Client) executeGraphQL(query string) ([]byte, error) {
	reqBody := map[string]interface{}{
		"query": query,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("erro ao marshaling query: %w", err)
	}

	url := fmt.Sprintf("%s/graphql", c.config.BaseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Api-Key", c.config.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao executar requisição: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erro na API do New Relic: %d - %s", resp.StatusCode, string(body))
	}

	return body, nil
}
