package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"

	"workflow/service"
)

var candidateTaskRoute = regexp.MustCompile(`^/v1/tasks/[1-9][0-9]*/(submit-design|audit/decision)$`)
var candidateUploadRoute = regexp.MustCompile(`^/v1/assets/upload-sessions(?:/[A-Za-z0-9_-]+/(complete|cancel))?$`)

func serveOAWorkflow(core http.Handler, logger *zap.Logger) {
	router := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/ready" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost || (!candidateTaskRoute.MatchString(r.URL.Path) && !candidateUploadRoute.MatchString(r.URL.Path)) {
			http.NotFound(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if path := os.Getenv("OA_WORKFLOW_ACCEPTANCE_TASK_FILE"); candidateTaskRoute.MatchString(r.URL.Path) && path != "" {
			if raw, err := os.ReadFile(path); err == nil {
				if id, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64); err == nil && id > 0 {
					r = r.WithContext(service.WithLocalAcceptanceTask(r.Context(), id))
				}
			}
		}
		core.ServeHTTP(w, r)
	})
	server := &http.Server{Addr: "127.0.0.1:18198", Handler: router, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 25 * time.Second, WriteTimeout: 90 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	logger.Info("OA workflow mutations listening", zap.String("address", server.Addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("OA workflow listener failed", zap.Error(err))
	}
}
