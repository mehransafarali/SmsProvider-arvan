package monitoring

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry                   *prometheus.Registry
	httpRequestsTotal          *prometheus.CounterVec
	httpRequestDuration        *prometheus.HistogramVec
	operatorAcceptanceDuration *prometheus.HistogramVec
	expressSLABreachesTotal    prometheus.Counter
}

func New() *Metrics {
	registry := prometheus.NewRegistry()

	httpRequestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "sms_gateway",
			Name:      "http_requests_total",
			Help:      "Total number of HTTP requests.",
		},
		[]string{"method", "route", "status"},
	)

	httpRequestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "sms_gateway",
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request duration in seconds.",
		},
		[]string{"method", "route", "status"},
	)

	operatorAcceptanceDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "sms_gateway",
			Name:      "operator_acceptance_duration_seconds",
			Help:      "Time from message creation to operator acceptance.",
		},
		[]string{"priority"},
	)

	expressSLABreachesTotal := prometheus.NewCounter(
		prometheus.CounterOpts{
			Namespace: "sms_gateway",
			Name:      "express_sla_breaches_total",
			Help:      "Total number of Express messages accepted after their SLA deadline.",
		},
	)

	registry.MustRegister(
		httpRequestsTotal,
		httpRequestDuration,
		operatorAcceptanceDuration,
		expressSLABreachesTotal,
	)

	return &Metrics{
		registry:                   registry,
		httpRequestsTotal:          httpRequestsTotal,
		httpRequestDuration:        httpRequestDuration,
		operatorAcceptanceDuration: operatorAcceptanceDuration,
		expressSLABreachesTotal:    expressSLABreachesTotal,
	}
}

func (m *Metrics) Middleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if c.Request().URL.Path == "/metrics" {
			return next(c)
		}

		startedAt := time.Now()
		err := next(c)

		status := c.Response().Status
		if status == 0 {
			status = http.StatusOK
		}

		route := c.Path()
		if route == "" {
			route = "unmatched"
		}

		labels := []string{
			c.Request().Method,
			route,
			strconv.Itoa(status),
		}

		m.httpRequestsTotal.WithLabelValues(labels...).Inc()
		m.httpRequestDuration.WithLabelValues(labels...).
			Observe(time.Since(startedAt).Seconds())

		return err
	}
}

func (m *Metrics) Handler(c echo.Context) error {
	promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{}).
		ServeHTTP(c.Response(), c.Request())

	return nil
}

func (m *Metrics) ObserveOperatorAcceptance(
	priority string,
	duration time.Duration,
) {
	m.operatorAcceptanceDuration.
		WithLabelValues(priority).
		Observe(duration.Seconds())
}

func (m *Metrics) IncExpressSLABreach() {
	m.expressSLABreachesTotal.Inc()
}
