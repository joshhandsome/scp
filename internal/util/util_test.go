package util

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/free5gc/openapi/models"
	"github.com/gin-gonic/gin"
)

func TestGinProblemJsonContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	GinProblemJson(c, &models.ProblemDetails{
		Title:  MALFORMED_REQUEST,
		Status: http.StatusBadRequest,
		Detail: "ueId is required",
	})

	if got := w.Result().Header.Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/problem+json")
	}
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}
