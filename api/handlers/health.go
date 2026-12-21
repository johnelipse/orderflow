package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type HealthResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
}

// HealthCheck godoc
// @Summary Check API health
// @Description Checks whether the API is running
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func HealthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, HealthResponse{
        Status:  "success",
        Message: "OrderFlow API is running",
    })
}