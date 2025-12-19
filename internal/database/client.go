package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"error-budget-monitor/internal/config"
	"error-budget-monitor/pkg/models"
)

type Client struct {
	config     *config.DatabaseConfig
	httpClient *http.Client
}

func NewClient(cfg *config.DatabaseConfig) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

func (c *Client) SaveErrorBudgets(errorBudgets []models.ErrorBudget) error {
	if len(errorBudgets) == 0 {
		return fmt.Errorf("nenhum error budget para salvar")
	}

	request := models.APIRequest{
		ErrorBudgets: errorBudgets,
	}

	jsonBody, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("erro ao fazer marshal dos dados: %w", err)
	}

	req, err := http.NewRequest("POST", c.config.APIEndpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("erro ao criar requisição: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro ao executar requisição: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("erro ao ler resposta: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("erro na API: %d - %s", resp.StatusCode, string(body))
	}

	var response models.APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("erro ao fazer parse da resposta: %w", err)
	}

	if !response.Success {
		return fmt.Errorf("erro retornado pela API: %s", response.Message)
	}

	fmt.Printf("Salvos %d error budgets com sucesso\n", response.Count)
	return nil
}

func (c *Client) SaveErrorBudget(errorBudget models.ErrorBudget) error {
	return c.SaveErrorBudgets([]models.ErrorBudget{errorBudget})
}

func (c *Client) TestConnection() error {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/health", c.config.APIEndpoint), nil)
	if err != nil {
		return fmt.Errorf("erro ao criar requisição de teste: %w", err)
	}

	if c.config.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro ao testar conexão: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("erro no teste de conexão: %d - %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *Client) GetEndpoint() string {
	return c.config.APIEndpoint
}
