package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"orders-service/internal/application/apperrors"
	"orders-service/internal/domain/order"
)

type OrderApplication interface {
	CreateOrder(ctx context.Context, customerID string, items []order.Item) (*order.Order, error)
	GetOrderByID(ctx context.Context, id string) (*order.Order, error)
	ListOrdersByStatus(ctx context.Context, status order.Status) ([]*order.Order, error)
	UpdateOrderStatus(ctx context.Context, id string, next order.Status) (*order.Order, error)
}

type OrderHandler struct {
	service OrderApplication
}

type createOrderRequest struct {
	CustomerID string                   `json:"customer_id" binding:"required"`
	Items      []createOrderRequestItem `json:"items" binding:"required,min=1,dive"`
}

type createOrderRequestItem struct {
	SKU       string  `json:"sku" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required,gt=0"`
	UnitPrice float64 `json:"unit_price" binding:"required,gte=0"`
}

type updateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type orderResponse struct {
	ID          string              `json:"id"`
	CustomerID  string              `json:"customer_id"`
	Items       []orderResponseItem `json:"items"`
	TotalAmount float64             `json:"total_amount"`
	Status      string              `json:"status"`
	CreatedAt   string              `json:"created_at"`
	UpdatedAt   string              `json:"updated_at"`
}

type orderResponseItem struct {
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewOrderHandler(service OrderApplication) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_argument", "invalid request payload")
		return
	}

	items := make([]order.Item, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, order.Item{
			SKU:       item.SKU,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	entity, err := h.service.CreateOrder(c.Request.Context(), req.CustomerID, items)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toOrderResponse(entity))
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if !isValidOrderID(id) {
		writeError(c, http.StatusBadRequest, "invalid_argument", "invalid order id")
		return
	}

	entity, err := h.service.GetOrderByID(c.Request.Context(), id)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, toOrderResponse(entity))
}

func (h *OrderHandler) ListOrdersByStatus(c *gin.Context) {
	status := order.Status(strings.TrimSpace(c.Query("status")))
	if !status.IsValid() {
		writeError(c, http.StatusBadRequest, "invalid_argument", "invalid status")
		return
	}

	entities, err := h.service.ListOrdersByStatus(c.Request.Context(), status)
	if err != nil {
		writeAppError(c, err)
		return
	}

	response := make([]orderResponse, 0, len(entities))
	for _, entity := range entities {
		response = append(response, toOrderResponse(entity))
	}

	c.JSON(http.StatusOK, response)
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if !isValidOrderID(id) {
		writeError(c, http.StatusBadRequest, "invalid_argument", "invalid order id")
		return
	}

	var req updateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_argument", "invalid request payload")
		return
	}

	entity, err := h.service.UpdateOrderStatus(c.Request.Context(), id, order.Status(req.Status))
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, toOrderResponse(entity))
}

func toOrderResponse(entity *order.Order) orderResponse {
	items := make([]orderResponseItem, 0, len(entity.Items))
	for _, item := range entity.Items {
		items = append(items, orderResponseItem{
			SKU:       item.SKU,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
	}

	return orderResponse{
		ID:          entity.ID,
		CustomerID:  entity.CustomerID,
		Items:       items,
		TotalAmount: entity.TotalAmount,
		Status:      string(entity.Status),
		CreatedAt:   entity.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   entity.UpdatedAt.Format(time.RFC3339),
	}
}

func writeAppError(c *gin.Context, err error) {
	var appErr *apperrors.Error
	if !errors.As(err, &appErr) {
		writeError(c, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	switch appErr.Code {
	case apperrors.CodeInvalidArgument:
		writeError(c, http.StatusBadRequest, string(appErr.Code), appErr.Message)
	case apperrors.CodeNotFound:
		writeError(c, http.StatusNotFound, string(appErr.Code), appErr.Message)
	case apperrors.CodeConflict:
		writeError(c, http.StatusConflict, string(appErr.Code), appErr.Message)
	default:
		writeError(c, http.StatusInternalServerError, string(apperrors.CodeInternal), "internal server error")
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, errorResponse{Code: code, Message: message})
}

func isValidOrderID(id string) bool {
	if len(id) != 24 {
		return false
	}

	for _, ch := range id {
		if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			continue
		}
		return false
	}

	return true
}
