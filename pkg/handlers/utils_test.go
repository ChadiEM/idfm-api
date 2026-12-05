package handlers

import (
	"errors"
	"idfm/pkg/internal/utils"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHandleGinError(t *testing.T) {
	for _, tc := range []struct {
		name        string
		err         error
		status      int
		contains    string
		notContains string
	}{
		{"request", &utils.RequestError{Message: "invalid input"}, http.StatusBadRequest, "invalid input", ""},
		{"upstream", errors.New("secret upstream URL"), http.StatusBadGateway, "upstream service unavailable", "secret upstream URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			handleGinError(c, tc.err)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) || (tc.notContains != "" && strings.Contains(w.Body.String(), tc.notContains)) {
				t.Fatalf("status %d, body %s", w.Code, w.Body.String())
			}
		})
	}
}
