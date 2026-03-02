package loyverse_api

import (
	"klar-api/internal/domain"
	"klar-api/pkg/logger"
)

type loyverseClient struct {
	logger  *logger.Logger
	baseURL string
}

func NewLoyverseClient(logger *logger.Logger, baseURL string) domain.LoyverseRepository {
	return &loyverseClient{
		logger:  logger,
		baseURL: baseURL,
	}
}

func (c *loyverseClient) GetDailySummary(storeID string, date string) (*domain.DailySummary, error) {
	c.logger.Info("Fetching daily summary for store %s on %s", storeID, date)

	// Sample data logic
	summary := &domain.DailySummary{
		Revenue:      1500.50,
		Transactions: 45,
		NewCustomers: 12,
	}

	c.logger.Info("Successfully fetched daily summary for store %s", storeID)
	return summary, nil
}

func (c *loyverseClient) GetTopProducts(storeID string, date string, limit int) ([]domain.ProductMetric, error) {
	c.logger.Info("Fetching top %d products for store %s on %s", limit, storeID, date)

	products := []domain.ProductMetric{
		{Name: "Latte", Quantity: 25},
		{Name: "Croissant", Quantity: 18},
		{Name: "Cappuccino", Quantity: 15},
	}

	if len(products) > limit {
		products = products[:limit]
	}

	c.logger.Info("Successfully fetched top products for store %s", storeID)
	return products, nil
}

func (c *loyverseClient) GetEmployeePerformance(storeID string, date string) ([]domain.EmployeePerformance, error) {
	c.logger.Info("Fetching employee performance for store %s on %s", storeID, date)

	performance := []domain.EmployeePerformance{
		{EmployeeName: "Alice", Sales: 800.0, Transactions: 20},
		{EmployeeName: "Bob", Sales: 700.5, Transactions: 25},
	}

	c.logger.Info("Successfully fetched employee performance for store %s", storeID)
	return performance, nil
}

func (c *loyverseClient) GetStoreInfo(storeID string) (*domain.StoreInfo, error) {
	c.logger.Info("Fetching store info for ID %s", storeID)

	info := &domain.StoreInfo{
		ID:   storeID,
		Name: "Main Street Cafe",
	}

	c.logger.Info("Successfully fetched store info for ID %s", storeID)
	return info, nil
}

func (c *loyverseClient) GetDateRangeMetrics(storeID string, start, end string) (*domain.DateRangeMetrics, error) {
	c.logger.Info("Fetching metrics for store %s from %s to %s", storeID, start, end)

	metrics := &domain.DateRangeMetrics{
		StartDate:    start,
		EndDate:      end,
		TotalRevenue: 10500.75,
	}

	c.logger.Info("Successfully fetched date range metrics for store %s", storeID)
	return metrics, nil
}
