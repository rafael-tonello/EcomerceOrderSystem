package router

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed docs/*
var swaggerFiles embed.FS

func openAPISpecHandler(c *gin.Context) {
	spec, err := fs.ReadFile(swaggerFiles, "docs/openapi.yaml")
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	c.Data(http.StatusOK, "application/yaml; charset=utf-8", spec)
}

func swaggerUIHandler(c *gin.Context) {
	html, err := fs.ReadFile(swaggerFiles, "docs/swagger-ui.html")
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", html)
}
