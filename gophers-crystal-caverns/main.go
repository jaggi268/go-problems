package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"archive-rescue-go-ops/internal/interview"
)

//go:embed index.html interview.html internal/workerpool/*.go
var gameFiles embed.FS

// newEvaluator picks the interview grader from the environment:
// INTERVIEW_EVALUATOR=rubric grades offline; anything else uses the local
// Ollama model (INTERVIEW_LLM_URL, INTERVIEW_LLM_MODEL), falling back to the
// rubric whenever the model is unavailable.
func newEvaluator() interview.Evaluator {
	if os.Getenv("INTERVIEW_EVALUATOR") == "rubric" {
		return interview.RubricEvaluator{}
	}
	timeout := 120 * time.Second
	if v := os.Getenv("INTERVIEW_LLM_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			timeout = d
		} else {
			log.Printf("ignoring INTERVIEW_LLM_TIMEOUT=%q: %v", v, err)
		}
	}
	return interview.NewOllamaEvaluator(os.Getenv("INTERVIEW_LLM_URL"), os.Getenv("INTERVIEW_LLM_MODEL"), timeout)
}

// loadBank uses the questions compiled into the binary, or the *.json files
// in INTERVIEW_QUESTIONS_DIR when it is set, so you can edit questions and
// restart without rebuilding.
func loadBank() (*interview.Bank, error) {
	if dir := os.Getenv("INTERVIEW_QUESTIONS_DIR"); dir != "" {
		return interview.LoadBank(os.DirFS(dir), ".")
	}
	return interview.DefaultBank()
}

func newHandler(bank *interview.Bank, ev interview.Evaluator) http.Handler {
	mux := http.NewServeMux()
	interview.NewServer(bank, interview.NewStore(2*time.Hour, 500), ev).Register(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/source/", http.StripPrefix("/source/", http.FileServer(http.FS(gameFiles))))
	mux.Handle("/", http.FileServer(http.FS(gameFiles)))
	return mux
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	bank, err := loadBank()
	if err != nil {
		log.Fatalf("load interview questions: %v", err)
	}
	evaluator := newEvaluator()
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           newHandler(bank, evaluator),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Println("Archive Rescue: Go Ops is ready at http://127.0.0.1:8080")
	log.Printf("Interview game at http://127.0.0.1:8080/interview.html (%d questions, grader: %s)", len(bank.Questions), evaluator.Name())
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown: %v", err)
		}
	}
}
