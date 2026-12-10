package config

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestAbbreviateUSStatesQueryOverride(t *testing.T) {
	c := New()
	for _, want := range []bool{true, false} {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/?image_location_abbreviate_us_states=%t", want), nil)
		ctx := echo.New().NewContext(req, httptest.NewRecorder())
		if err := c.ConfigWithOverrides(ctx.QueryParams(), ctx); err != nil {
			t.Fatalf("ConfigWithOverrides error: %v", err)
		}
		if got := c.ImageLocation.AbbreviateUSStates; got != want {
			t.Errorf("AbbreviateUSStates = %t, want %t", got, want)
		}
	}
}
