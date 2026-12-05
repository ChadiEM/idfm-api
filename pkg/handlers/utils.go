package handlers

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"idfm/pkg/internal/utils"
	"log"
	"net/http"
	"slices"
)

func validateTransportType(transportType string) (string, error) {
	if slices.Contains(utils.AllowedTransportTypes, transportType) {
		return transportType, nil
	}
	return "", &utils.RequestError{Message: fmt.Sprintf("Invalid transport type: %s. Valid types: %s", transportType, utils.AllowedTransportTypes)}
}

func handleGinError(c *gin.Context, err error) {
	var requestError *utils.RequestError
	if errors.As(err, &requestError) {
		c.JSON(http.StatusBadRequest, gin.H{"request error": err.Error()})
		return
	}
	log.Printf("upstream request failed: %v", err)
	c.JSON(http.StatusBadGateway, gin.H{"error": "upstream service unavailable"})
	return
}
