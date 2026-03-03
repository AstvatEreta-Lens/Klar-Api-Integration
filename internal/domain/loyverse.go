package domain

type DailySummary struct {
	Revenue      float64 `json:"revenue"`
	Transactions int     `json:"transactions"`
	NewCustomers int     `json:"new_customers"`
}

type ProductMetric struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type EmployeePerformance struct {
	EmployeeName string  `json:"employee_name"`
	Sales        float64 `json:"sales"`
	Transactions int     `json:"transactions"`
}

type StoreInfo struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	State       string  `json:"state"`
	PostalCode  string  `json:"postal_code"`
	Country     string  `json:"country"`
	PhoneNumber string  `json:"phone_number"`
	Description string  `json:"description"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	DeletedAt   *string `json:"deleted_at"`
}

type DateRangeMetrics struct {
	StartDate    string  `json:"start_date"`
	EndDate      string  `json:"end_date"`
	TotalRevenue float64 `json:"total_revenue"`
}

type LoyverseRepository interface {
	GetDailySummary(storeID string, date string) (*DailySummary, error)
	GetTopProducts(storeID string, date string, limit int) ([]ProductMetric, error)
	GetEmployeePerformance(storeID string, date string) ([]EmployeePerformance, error)
	GetStoreInfo(storeID string) (*StoreInfo, error)
	GetDateRangeMetrics(storeID string, start, end string) (*DateRangeMetrics, error)
}
