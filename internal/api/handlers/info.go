package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetInfo(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}
