package handlers

import (
	"context"
	"github.com/gin-gonic/gin"
	"idfm/pkg/internal/line"
	"idfm/pkg/internal/stop"
	"idfm/pkg/internal/time"
	"idfm/pkg/internal/utils"
	"net/http"
)

func IDFMTimeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		transportType, err := validateTransportType(c.Param("type"))
		if err != nil {
			handleGinError(c, err)
			return
		}
		transportId := c.Param("id")
		stopName := c.Param("stop")

		operator := c.Query("operator")
		dir := c.Query("direction")
		platform := c.Query("platform")

		for _, field := range []struct {
			name, value string
			optional    bool
		}{{"stop", stopName, false}, {"direction", dir, true}, {"platform", platform, true}} {
			if err := utils.ValidateQueryValue(field.name, field.value, field.optional); err != nil {
				handleGinError(c, err)
				return
			}
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), utils.RequestTimeout)
		defer cancel()
		lineID, err := line.GetLineDetailsOrCache(ctx, transportType, transportId, operator)
		if err != nil {
			handleGinError(c, err)
			return
		}

		stopIDs, err := stop.GetStopIDs(ctx, lineID, stopName)
		if err != nil {
			handleGinError(c, err)
			return
		}

		allTimings, err := time.GetAllTimings(ctx, stopIDs)
		if err != nil {
			handleGinError(c, err)
			return
		}

		results := time.FindResults(allTimings, lineID, stopIDs, stopName, dir, platform)

		c.JSON(http.StatusOK, results)
	}
}
