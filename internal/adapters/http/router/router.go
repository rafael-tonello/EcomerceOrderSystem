package router

import (
	"github.com/gin-gonic/gin"

	"orders-service/internal/adapters/http/handlers"
	"orders-service/internal/adapters/http/middleware"
)

func New(orderHandler *handlers.OrderHandler) *gin.Engine {
	engine := gin.New()
	engine.Use(middleware.RequestID(), middleware.StructuredLogger(), gin.Recovery())

	healthHandler := handlers.NewHealthHandler()
	engine.GET("/health", healthHandler.Handle)
	engine.GET("/openapi.yaml", openAPISpecHandler)
	engine.GET("/swagger", swaggerUIHandler)
	engine.GET("/swagger/", swaggerUIHandler)

	if orderHandler != nil {
		engine.POST("/orders", orderHandler.CreateOrder)
		engine.GET("/orders", orderHandler.ListOrdersByStatus)
		engine.GET("/orders/:id", orderHandler.GetOrderByID)
		engine.PATCH("/orders/:id/status", orderHandler.UpdateOrderStatus)
	}

	return engine
}
