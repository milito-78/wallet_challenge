package handlers

import (
	"github/spshop/wallet/api/resources"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func (h *Handler) Health(c echo.Context) error {

	return c.JSON(http.StatusOK, resources.HealthResource{Status: "OK"})
}

func (h *Handler) Metrics() echo.HandlerFunc {
	return echo.WrapHandler(promhttp.Handler())
}
