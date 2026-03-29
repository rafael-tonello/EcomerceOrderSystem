package router

import (
	"github.com/gin-gonic/gin"

	"orders-service/internal/adapters/http/handlers"
)

func New(orderHandler *handlers.OrderHandler) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	healthHandler := handlers.NewHealthHandler()
	engine.GET("/health", healthHandler.Handle)

	if orderHandler != nil {
		engine.POST("/orders", orderHandler.CreateOrder)
		engine.GET("/orders/:id", orderHandler.GetOrderByID)
		engine.PATCH("/orders/:id/status", orderHandler.UpdateOrderStatus)
	}

	return engine
}
