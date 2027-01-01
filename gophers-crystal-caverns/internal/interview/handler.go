package interview

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
)

// StatusChecker is implemented by evaluators that can report readiness.
type StatusChecker interface {
	Status(ctx context.Context) (available bool, detail string)
}

// Warmer is implemented by evaluators that can prepare for a question before
// its answer arrives.
type Warmer interface {
	Warm(ctx context.Context, q Question)
}

// Server exposes the interview game over HTTP.
type Server struct {
	Bank      *Bank
	Store     *Store
	Evaluator Evaluator
	Shuffle   func([]Question)
}

// NewServer returns a server with a random question order.
func NewServer(bank *Bank, store *Store, ev Evaluator) *Server {
	return &Server{
		Bank:      bank,
		Store:     store,
		Evaluator: ev,
		Shuffle: func(qs []Question) {
			rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
		},
	}
}

// Register mounts the API routes on mux under /api/interview/.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/interview/config", s.config)
	mux.HandleFunc("POST /api/interview/sessions", s.start)
	mux.HandleFunc("GET /api/interview/sessions/{id}", s.get)
	mux.HandleFunc("POST /api/interview/sessions/{id}/answers", s.answer)
}

type topicInfo struct {
	Topic
	Count int `json:"count"`
}

func (s *Server) config(w http.ResponseWriter, r *http.Request) {
	topics := make([]topicInfo, 0, len(s.Bank.Topics))
	for _, t := range s.Bank.Topics {
		n := 0
		for _, q := range s.Bank.Questions {
			if q.Topic == t.ID {
				n++
			}
		}
		topics = append(topics, topicInfo{Topic: t, Count: n})
	}
	ev := map[string]any{"name": s.Evaluator.Name(), "available": true, "detail": "offline rubric grading"}
	if sc, ok := s.Evaluator.(StatusChecker); ok {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		available, detail := sc.Status(ctx)
		ev["available"], ev["detail"] = available, detail
	}
	writeJSON(w, http.StatusOK, map[string]any{"topics": topics, "evaluator": ev, "questions": len(s.Bank.Questions), "levels": validLevels})
}

type startRequest struct {
	Player string   `json:"player"`
	Topics []string `json:"topics"`
	Levels []string `json:"levels"`
	Count  int      `json:"count"`
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Count <= 0 {
		req.Count = 5
	}
	req.Count = min(req.Count, 25)
	player := strings.TrimSpace(req.Player)
	if len([]rune(player)) > 40 {
		player = string([]rune(player)[:40])
	}
	if player == "" {
		player = "Candidate"
	}
	qs, err := s.Bank.Pick(req.Topics, req.Levels, req.Count, s.Shuffle)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sess, err := s.Store.Create(s.Bank, player, qs)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	s.warm(sess)
	writeJSON(w, http.StatusCreated, sess.View())
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.Store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "interview not found or expired")
		return
	}
	writeJSON(w, http.StatusOK, sess.View())
}

type answerRequest struct {
	Answer string `json:"answer"`
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.Store.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "interview not found or expired")
		return
	}
	var req answerRequest
	if !decode(w, r, &req) {
		return
	}
	ev, err := sess.Submit(r.Context(), s.Evaluator, req.Answer)
	switch {
	case errors.Is(err, ErrFinished):
		writeError(w, http.StatusConflict, err.Error())
		return
	case errors.Is(err, ErrBusy):
		writeError(w, http.StatusTooManyRequests, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	s.warm(sess)
	writeJSON(w, http.StatusOK, map[string]any{"evaluation": ev, "session": sess.View()})
}

// warm prepares the evaluator for the session's current question in the background.
func (s *Server) warm(sess *Session) {
	warmer, ok := s.Evaluator.(Warmer)
	if !ok {
		return
	}
	if q, ok := sess.current(); ok {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			warmer.Warm(ctx, q)
		}()
	}
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client may have gone; nothing to do
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
