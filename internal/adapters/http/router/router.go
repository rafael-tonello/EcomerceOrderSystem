package router

import (
	"github.com/gin-gonic/gin"

	"orders-service/internal/adapters/http/handlers"
)

func New() *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	healthHandler := handlers.NewHealthHandler()
	engine.GET("/health", healthHandler.Handle)

	return engine
}
