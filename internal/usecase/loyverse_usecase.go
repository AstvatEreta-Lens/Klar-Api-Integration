package usecase

import (
	"klar-api/internal/domain"
)

type LoyverseUseCase interface {
	GetDailySummary(storeID, date string) (*domain.DailySummary, error)
	GetTopProducts(storeID, date string, limit int) ([]domain.ProductMetric, error)
	GetEmployeePerformance(storeID, date string) ([]domain.EmployeePerformance, error)
	GetStoreInfo(storeID string) (*domain.StoreInfo, error)
	GetDateRangeMetrics(storeID, start, end string) (*domain.DateRangeMetrics, error)
}

type loyverseUseCase struct {
	repo domain.LoyverseRepository
}

func NewLoyverseUseCase(repo domain.LoyverseRepository) LoyverseUseCase {
	return &loyverseUseCase{repo: repo}
}

func (u *loyverseUseCase) GetDailySummary(storeID, date string) (*domain.DailySummary, error) {
	return u.repo.GetDailySummary(storeID, date)
}

func (u *loyverseUseCase) GetTopProducts(storeID, date string, limit int) ([]domain.ProductMetric, error) {
	return u.repo.GetTopProducts(storeID, date, limit)
}

func (u *loyverseUseCase) GetEmployeePerformance(storeID, date string) ([]domain.EmployeePerformance, error) {
	return u.repo.GetEmployeePerformance(storeID, date)
}

func (u *loyverseUseCase) GetStoreInfo(storeID string) (*domain.StoreInfo, error) {
	return u.repo.GetStoreInfo(storeID)
}

func (u *loyverseUseCase) GetDateRangeMetrics(storeID, start, end string) (*domain.DateRangeMetrics, error) {
	return u.repo.GetDateRangeMetrics(storeID, start, end)
}
