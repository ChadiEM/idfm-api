package handlers

import (
	"context"
	"github.com/gin-gonic/gin"
	"idfm/pkg/internal/line"
	"idfm/pkg/internal/utils"
	"net/http"
)

func IDFMLineHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		transportType, err := validateTransportType(c.Param("type"))
		if err != nil {
			handleGinError(c, err)
			return
		}
		transportId := c.Param("id")

		operator := c.Query("operator")

		ctx, cancel := context.WithTimeout(c.Request.Context(), utils.RequestTimeout)
		defer cancel()
		lineID, err := line.GetLineDetailsOrCache(ctx, transportType, transportId, operator)
		if err != nil {
			handleGinError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"id": lineID})
	}
}
