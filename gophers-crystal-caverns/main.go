package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"archive-rescue-go-ops/internal/interview"
	"archive-rescue-go-ops/internal/voice"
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

// listenAddr is the loopback address to serve on. PORT overrides the default
// 8080 for machines where another program already uses it.
func listenAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return net.JoinHostPort("127.0.0.1", port)
}

// openVoice loads Mira's natural voice from INTERVIEW_VOICE_DIR or the default
// folder. It returns nil when the voice isn't installed, and the page then
// uses the browser's voice.
func openVoice() *voice.Speaker {
	dir := os.Getenv("INTERVIEW_VOICE_DIR")
	if dir == "" {
		dir = voice.DefaultDir()
	}
	speaker, err := voice.Open(dir)
	if err != nil {
		log.Printf("natural voice is off: %v", err)
		return nil
	}
	return speaker
}

func newHandler(bank *interview.Bank, ev interview.Evaluator, speaker *voice.Speaker) http.Handler {
	mux := http.NewServeMux()
	interview.NewServer(bank, interview.NewStore(2*time.Hour, 500), ev).Register(mux)
	speaker.Register(mux)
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
	addr := listenAddr()
	server := &http.Server{
		Addr:              addr,
		Handler:           newHandler(bank, evaluator, openVoice()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Printf("Archive Rescue: Go Ops is ready at http://%s", addr)
	log.Printf("Interview game at http://%s/interview.html (%d questions, grader: %s)", addr, len(bank.Questions), evaluator.Name())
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
