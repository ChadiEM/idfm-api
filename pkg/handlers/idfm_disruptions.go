package handlers

import (
	"github.com/gin-gonic/gin"
	"idfm/pkg/internal/line"
	"idfm/pkg/internal/time"
	"net/http"
)

// DisruptionsResponse is the disruptions API response; it applies to the whole line
type DisruptionsResponse struct {
	Disrupted   bool                  `json:"disrupted"`
	Disruptions []time.LineDisruption `json:"disruptions"`
}

func IDFMDisruptionsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		transportType, err := validateTransportType(c.Param("type"))
		if err != nil {
			handleGinError(c, err)
			return
		}

		lineID, err := line.GetLineDetailsOrCache(transportType, c.Param("id"), c.Query("operator"))
		if err != nil {
			handleGinError(c, err)
			return
		}

		disruptions, err := time.GetLineDisruptions(lineID)
		if err != nil {
			handleGinError(c, err)
			return
		}

		c.JSON(http.StatusOK, DisruptionsResponse{Disrupted: len(disruptions) > 0, Disruptions: disruptions})
	}
}
