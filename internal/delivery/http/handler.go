package http

import (
	"klar-api/internal/domain"
	"klar-api/internal/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	loyUseCase usecase.LoyverseUseCase
	cupUseCase usecase.ClickUpUseCase
}

func NewHandler(loyUseCase usecase.LoyverseUseCase, cupUseCase usecase.ClickUpUseCase) *Handler {
	return &Handler{
		loyUseCase: loyUseCase,
		cupUseCase: cupUseCase,
	}
}

// LOYVERSE Handlers

// GetDailySummary godoc
// @Summary      Get daily summary
// @Description  Fetch revenue, transactions, and new customers for a specific store and date
// @Tags         Loyverse
// @Accept       json
// @Produce      json
// @Param        store_id  query     string  true  "Store ID"
// @Param        date      query     string  true  "Date (YYYY-MM-DD)"
// @Success      200       {object}  domain.DailySummary
// @Failure      400       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Router       /api/v1/loyverse/summary [get]
func (h *Handler) GetDailySummary(c *gin.Context) {
	storeID := c.Query("store_id")
	date := c.Query("date")

	if storeID == "" || date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "store_id and date are required"})
		return
	}

	summary, err := h.loyUseCase.GetDailySummary(storeID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, summary)
}

// GetTopProducts godoc
// @Summary      Get top selling products
// @Description  Fetch top selling products for a specific store and date
// @Tags         Loyverse
// @Accept       json
// @Produce      json
// @Param        store_id  query     string  true   "Store ID"
// @Param        date      query     string  true   "Date (YYYY-MM-DD)"
// @Param        limit     query     int     false  "Limit (default 5)"
// @Success      200       {array}   domain.ProductMetric
// @Router       /api/v1/loyverse/top-products [get]
func (h *Handler) GetTopProducts(c *gin.Context) {
	storeID := c.Query("store_id")
	date := c.Query("date")
	limitStr := c.DefaultQuery("limit", "5")
	limit, _ := strconv.Atoi(limitStr)

	products, err := h.loyUseCase.GetTopProducts(storeID, date, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, products)
}

// GetEmployeePerformance godoc
// @Summary      Get employee performance metrics
// @Description  Fetch sales and transaction counts per employee for a specific store and date
// @Tags         Loyverse
// @Accept       json
// @Produce      json
// @Param        store_id  query     string  true  "Store ID"
// @Param        date      query     string  true  "Date (YYYY-MM-DD)"
// @Success      200       {array}   domain.EmployeePerformance
// @Router       /api/v1/loyverse/employee-performance [get]
func (h *Handler) GetEmployeePerformance(c *gin.Context) {
	storeID := c.Query("store_id")
	date := c.Query("date")

	performance, err := h.loyUseCase.GetEmployeePerformance(storeID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, performance)
}

// GetStoreInfo godoc
// @Summary      Get store metadata
// @Description  Fetch detailed information about a store by its ID
// @Tags         Loyverse
// @Accept       json
// @Produce      json
// @Param        store_id  path      string  true  "Store ID"
// @Success      200       {object}  domain.StoreInfo
// @Router       /api/v1/loyverse/store/{store_id} [get]
func (h *Handler) GetStoreInfo(c *gin.Context) {
	storeID := c.Param("store_id")

	info, err := h.loyUseCase.GetStoreInfo(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

// GetDateRangeMetrics godoc
// @Summary      Get aggregated metrics for a date range
// @Description  Fetch revenue and other metrics between two dates
// @Tags         Loyverse
// @Accept       json
// @Produce      json
// @Param        store_id    query     string  true  "Store ID"
// @Param        start_date  query     string  true  "Start Date (YYYY-MM-DD)"
// @Param        end_date    query     string  true  "End Date (YYYY-MM-DD)"
// @Success      200         {object}  domain.DateRangeMetrics
// @Router       /api/v1/loyverse/metrics [get]
func (h *Handler) GetDateRangeMetrics(c *gin.Context) {
	storeID := c.Query("store_id")
	start := c.Query("start_date")
	end := c.Query("end_date")

	metrics, err := h.loyUseCase.GetDateRangeMetrics(storeID, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, metrics)
}

// CLICKUP Handlers

// CreateClickUpTask godoc
// @Summary      Create a new ClickUp task
// @Description  Insert a new task into a specific ClickUp list
// @Tags         ClickUp
// @Accept       json
// @Produce      json
// @Param        list_id  query     string              true  "List ID"
// @Param        task     body      domain.ClickUpTask  true  "Task content"
// @Success      201      {object}  domain.ClickUpTask
// @Router       /api/v1/clickup/tasks [post]
func (h *Handler) CreateClickUpTask(c *gin.Context) {
	listID := c.Query("list_id")
	var task domain.ClickUpTask
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.cupUseCase.CreateTask(listID, task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

// UpdateClickUpTask godoc
// @Summary      Update an existing ClickUp task
// @Description  Modify task details in ClickUp
// @Tags         ClickUp
// @Accept       json
// @Produce      json
// @Param        task_id  path      string              true  "Task ID"
// @Param        task     body      domain.ClickUpTask  true  "Updated content"
// @Success      200      {object}  map[string]string
// @Router       /api/v1/clickup/tasks/{task_id} [put]
func (h *Handler) UpdateClickUpTask(c *gin.Context) {
	taskID := c.Param("task_id")
	var task domain.ClickUpTask
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.cupUseCase.UpdateTask(taskID, task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// GetClickUpTaskDetails godoc
// @Summary      Get ClickUp task details
// @Description  Fetch all info for a single ClickUp task
// @Tags         ClickUp
// @Accept       json
// @Produce      json
// @Param        task_id  path      string  true  "Task ID"
// @Success      200      {object}  domain.ClickUpTask
// @Router       /api/v1/clickup/tasks/{task_id} [get]
func (h *Handler) GetClickUpTaskDetails(c *gin.Context) {
	taskID := c.Param("task_id")

	task, err := h.cupUseCase.GetTaskDetails(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

// AddClickUpComment godoc
// @Summary      Add a comment to ClickUp task
// @Description  Post a new comment text to a specific task
// @Tags         ClickUp
// @Accept       json
// @Produce      json
// @Param        task_id  path      string  true  "Task ID"
// @Param        comment  body      domain.ClickUpCommentRequest  true  "Comment payload"
// @Success      200      {object}  map[string]string
// @Router       /api/v1/clickup/tasks/{task_id}/comment [post]
func (h *Handler) AddClickUpComment(c *gin.Context) {
	taskID := c.Param("task_id")
	var req domain.ClickUpCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.cupUseCase.AddComment(taskID, req.Comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "comment added"})
}

// AssignClickUpTask godoc
// @Summary      Assign user to ClickUp task
// @Description  Set an assignee for a specific ClickUp task
// @Tags         ClickUp
// @Accept       json
// @Produce      json
// @Param        task_id  path      string  true  "Task ID"
// @Param        assignee body      domain.ClickUpAssignRequest  true  "Assignee payload"
// @Success      200      {object}  map[string]string
// @Router       /api/v1/clickup/tasks/{task_id}/assign [post]
func (h *Handler) AssignClickUpTask(c *gin.Context) {
	taskID := c.Param("task_id")
	var req domain.ClickUpAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.cupUseCase.AssignTask(taskID, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "task assigned"})
}
