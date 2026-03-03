package loyverse_api

import (
	"klar-api/internal/domain"
	"klar-api/pkg/logger"

	"github.com/go-resty/resty/v2"
)

type loyverseClient struct {
	logger *logger.Logger
	client *resty.Client
}

func NewLoyverseClient(logger *logger.Logger, baseURL, apiKey string) domain.LoyverseRepository {
	client := resty.New().
		SetBaseURL(baseURL).
		SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Content-Type", "application/json")

	return &loyverseClient{
		logger: logger,
		client: client,
	}
}

func (c *loyverseClient) GetDailySummary(storeID string, date string) (*domain.DailySummary, error) {
	c.logger.Info("Fetching daily summary for store %s on %s", storeID, date)

	// In a real Loyverse implementation, you might need to fetch multiple endpoints
	// like /receipts to calculate summary if a direct summary endpoint isn't available.
	// This is a representative implementation.
	var result struct {
		Receipts []struct {
			TotalAmount float64 `json:"total_amount"`
		} `json:"receipts"`
	}

	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"store_id":       storeID,
			"created_at_min": date + "T00:00:00Z",
			"created_at_max": date + "T23:59:59Z",
		}).
		SetResult(&result).
		Get("/receipts")

	if err != nil {
		c.logger.Error("Failed to fetch Loyverse receipts: %v", err)
		return nil, err
	}

	if resp.IsError() {
		c.logger.Error("Loyverse API error: %s", resp.String())
		return nil, domain.ErrExternalAPI
	}

	summary := &domain.DailySummary{
		Revenue:      0,
		Transactions: len(result.Receipts),
	}
	for _, r := range result.Receipts {
		summary.Revenue += r.TotalAmount
	}

	c.logger.Info("Successfully fetched daily summary for store %s", storeID)
	return summary, nil
}

func (c *loyverseClient) GetTopProducts(storeID string, date string, limit int) ([]domain.ProductMetric, error) {
	c.logger.Info("Fetching top %d products for store %s on %s", limit, storeID, date)

	// Real implementation would fetch analytical data
	var result []domain.ProductMetric
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"store_id": storeID,
			"date":     date,
		}).
		SetResult(&result).
		Get("/analytics/top-products") // Illustrative endpoint

	if err != nil {
		c.logger.Error("Failed to fetch Loyverse top products: %v", err)
		return nil, err
	}

	if resp.IsError() {
		// If endpoint doesn't exist yet in mock, return empty but log
		c.logger.Error("Loyverse API error: %s", resp.String())
		return nil, domain.ErrExternalAPI
	}

	return result, nil
}

func (c *loyverseClient) GetEmployeePerformance(storeID string, date string) ([]domain.EmployeePerformance, error) {
	c.logger.Info("Fetching employee performance for store %s on %s", storeID, date)

	var result []domain.EmployeePerformance
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"store_id": storeID,
			"date":     date,
		}).
		SetResult(&result).
		Get("/analytics/employees") // Illustrative endpoint

	if err != nil {
		c.logger.Error("Failed to fetch Loyverse employee performance: %v", err)
		return nil, err
	}

	if resp.IsError() {
		c.logger.Error("Loyverse API error: %s", resp.String())
		return nil, domain.ErrExternalAPI
	}

	return result, nil
}

func (c *loyverseClient) GetStoreInfo(storeID string) (*domain.StoreInfo, error) {
	c.logger.Info("Fetching store info for ID %s", storeID)

	var result domain.StoreInfo
	resp, err := c.client.R().
		SetResult(&result).
		Get("/stores/" + storeID)

	if err != nil {
		c.logger.Error("Failed to fetch Loyverse store info: %v", err)
		return nil, err
	}

	if resp.IsError() {
		c.logger.Error("Loyverse API error: %s", resp.String())
		return nil, domain.ErrExternalAPI
	}

	c.logger.Info("Successfully fetched Loyverse store info for ID %s", storeID)
	return &result, nil
}

func (c *loyverseClient) GetDateRangeMetrics(storeID string, start, end string) (*domain.DateRangeMetrics, error) {
	c.logger.Info("Fetching metrics for store %s from %s to %s", storeID, start, end)

	var result struct {
		TotalRevenue float64 `json:"total_revenue"`
	}
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"store_id":       storeID,
			"created_at_min": start + "T00:00:00Z",
			"created_at_max": end + "T23:59:59Z",
		}).
		SetResult(&result).
		Get("/analytics/revenue") // Illustrative endpoint

	if err != nil {
		c.logger.Error("Failed to fetch Loyverse metrics: %v", err)
		return nil, err
	}

	if resp.IsError() {
		c.logger.Error("Loyverse API error: %s", resp.String())
		return nil, domain.ErrExternalAPI
	}

	metrics := &domain.DateRangeMetrics{
		StartDate:    start,
		EndDate:      end,
		TotalRevenue: result.TotalRevenue,
	}

	return metrics, nil
}
