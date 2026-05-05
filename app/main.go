package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	buildVersion = "1.0.0"
	buildCommit  = os.Getenv("GIT_COMMIT")
	buildTime    = os.Getenv("BUILD_TIME")

	requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_requests_total",
			Help: "Total number of requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	responseTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_response_time_seconds",
			Help:    "Response time in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1},
		},
		[]string{"method", "endpoint"},
	)

	activeConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "app_active_connections",
			Help: "Number of active connections",
		},
	)

	appVersion = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "app_version_info",
			Help: "App version information",
		},
		[]string{"version", "commit"},
	)

	ordersTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_orders_total",
			Help: "Total number of orders",
		},
		[]string{"status", "payment_method"},
	)

	orderAmount = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_order_amount_dollars",
			Help:    "Order amount in dollars",
			Buckets: []float64{10, 25, 50, 100, 250, 500, 1000, 2500, 5000},
		},
		[]string{"status"},
	)

	userLogins = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_user_logins_total",
			Help: "Total number of user logins",
		},
		[]string{"status", "method"},
	)

	httpRequestSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_request_size_bytes",
			Help:    "HTTP request size in bytes",
			Buckets: []float64{128, 256, 512, 1024, 2048, 4096, 8192},
		},
		[]string{"method", "endpoint"},
	)

	httpResponseSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: []float64{128, 256, 512, 1024, 2048, 4096, 8192, 16384},
		},
		[]string{"method", "endpoint", "status"},
	)

	serverStartedAt = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "app_server_started_at_seconds",
			Help: "Server start timestamp in seconds",
		},
	)

	isReady atomic.Bool
)

func init() {
	prometheus.MustRegister(
		requestsTotal,
		responseTime,
		activeConnections,
		appVersion,
		ordersTotal,
		orderAmount,
		userLogins,
		httpRequestSize,
		httpResponseSize,
		serverStartedAt,
	)

	appVersion.WithLabelValues(buildVersion, buildCommit).Set(1)
	serverStartedAt.Set(float64(time.Now().Unix()))
}

type statusWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.written {
		w.statusCode = code
		w.ResponseWriter.WriteHeader(code)
		w.written = true
	}
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		activeConnections.Inc()

		wrapped := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		elapsed := time.Since(start).Seconds()
		status := fmt.Sprintf("%d", wrapped.statusCode)

		requestsTotal.WithLabelValues(r.Method, r.URL.Path, status).Inc()
		responseTime.WithLabelValues(r.Method, r.URL.Path).Observe(elapsed)
		httpRequestSize.WithLabelValues(r.Method, r.URL.Path).Observe(float64(r.ContentLength))

		if r.ContentLength > 0 {
			httpResponseSize.WithLabelValues(r.Method, r.URL.Path, status).Observe(float64(r.ContentLength))
		}

		activeConnections.Dec()
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "healthy", "version": "%s", "timestamp": "%s"}`,
		buildVersion, time.Now().Format(time.RFC3339))
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if !isReady.Load() {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, `{"status": "not_ready", "reason": "initializing"}`)
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "ready", "version": "%s", "timestamp": "%s"}`,
		buildVersion, time.Now().Format(time.RFC3339))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	hostname, _ := os.Hostname()
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"message": "Hello from DevOps App!", "hostname": "%s", "version": "%s"}`,
		hostname, buildVersion)
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := "completed"
	paymentMethod := "credit_card"

	amount := 99.99
	fmt.Sscanf(r.URL.Query().Get("amount"), "%f", &amount)

	ordersTotal.WithLabelValues(status, paymentMethod).Inc()
	orderAmount.WithLabelValues(status).Observe(amount)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"order_id": "ORD-%d", "status": "%s", "amount": %.2f, "timestamp": "%s"}`,
		time.Now().UnixNano(), status, amount, time.Now().Format(time.RFC3339))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	method := r.URL.Query().Get("method")
	if method == "" {
		method = "password"
	}

	status := "success"
	userLogins.WithLabelValues(status, method).Inc()

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"user_id": "user-123", "login_status": "%s", "timestamp": "%s"}`,
		status, time.Now().Format(time.RFC3339))
}

func main() {
	isReady.Store(true)

	mux := http.NewServeMux()

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/health/ready", readyHandler)
	mux.HandleFunc("/order", orderHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.Handle("/metrics", promhttp.Handler())

	handler := metricsMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		fmt.Printf("Starting DevOps App v%s on port %s\n", buildVersion, port)
		fmt.Printf("Build: commit=%s, time=%s\n", buildCommit, buildTime)
		fmt.Printf("Health: http://localhost:%s/health\n", port)
		fmt.Printf("Ready:  http://localhost:%s/health/ready\n", port)
		fmt.Printf("Metrics: http://localhost:%s/metrics\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	isReady.Store(false)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Server forced to shutdown: %v\n", err)
	}

	fmt.Println("Server exited properly")
}