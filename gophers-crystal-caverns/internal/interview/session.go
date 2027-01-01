package interview

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
)

// Result pairs a question with the player's answer and its grade.
type Result struct {
	Question   QuestionView `json:"question"`
	Answer     string       `json:"answer"`
	Evaluation Evaluation   `json:"evaluation"`
}

// QuestionView is the part of a question shown to the player.
type QuestionView struct {
	ID        string `json:"id"`
	Topic     string `json:"topic"`
	TopicName string `json:"topicName"`
	Level     string `json:"level"`
	Prompt    string `json:"prompt"`
	Reference string `json:"reference"`
}

func (s *Session) viewOf(q Question) QuestionView {
	t, _ := s.bank.TopicByID(q.Topic)
	return QuestionView{ID: q.ID, Topic: q.Topic, TopicName: t.Name, Level: q.Level, Prompt: q.Prompt, Reference: t.Reference}
}

// TopicScore is the average for one topic.
type TopicScore struct {
	Topic   string  `json:"topic"`
	Name    string  `json:"name"`
	Average float64 `json:"average"`
	Count   int     `json:"count"`
}

// Summary is the end-of-interview report.
type Summary struct {
	Score      int          `json:"score"`
	MaxScore   int          `json:"maxScore"`
	Percent    int          `json:"percent"`
	Level      string       `json:"level"`
	Topics     []TopicScore `json:"topics"`
	Strongest  string       `json:"strongest,omitempty"`
	Weakest    string       `json:"weakest,omitempty"`
	StudyNext  []string     `json:"studyNext"`
	Recommends []string     `json:"recommends"`
}

// Session is one interview in progress.
type Session struct {
	ID        string
	Player    string
	bank      *Bank
	created   time.Time
	mu        sync.Mutex
	questions []Question
	results   []Result
	grading   bool
}

// View is the JSON shape of a session.
type View struct {
	ID       string        `json:"id"`
	Player   string        `json:"player"`
	Index    int           `json:"index"`
	Total    int           `json:"total"`
	Done     bool          `json:"done"`
	Score    int           `json:"score"`
	MaxSoFar int           `json:"maxSoFar"`
	Question *QuestionView `json:"question,omitempty"`
	Results  []Result      `json:"results"`
	Summary  *Summary      `json:"summary,omitempty"`
}

// Errors returned by Session.Submit.
var (
	ErrFinished = errors.New("interview already finished")
	ErrBusy     = errors.New("previous answer is still being graded")
)

// MaxAnswerLen caps an answer's length in bytes.
const MaxAnswerLen = 6000

// Submit grades the answer to the current question and moves on. The grade
// runs without holding the lock, so a slow model never blocks reads.
func (s *Session) Submit(ctx context.Context, ev Evaluator, answer string) (Evaluation, error) {
	answer = strings.TrimSpace(answer)
	if len(answer) > MaxAnswerLen {
		answer = answer[:MaxAnswerLen]
	}
	s.mu.Lock()
	if len(s.results) >= len(s.questions) {
		s.mu.Unlock()
		return Evaluation{}, ErrFinished
	}
	if s.grading {
		s.mu.Unlock()
		return Evaluation{}, ErrBusy
	}
	s.grading = true
	q := s.questions[len(s.results)]
	s.mu.Unlock()

	var (
		grade Evaluation
		err   error
	)
	if answer == "" || IsDontKnow(answer) {
		grade, err = RubricEvaluator{}.Evaluate(ctx, q, "")
		grade.Score, grade.Verdict = 0, "No problem: let's walk through it together"
		grade.Strengths, grade.Note = nil, ""
	} else {
		grade, err = ev.Evaluate(ctx, q, answer)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.grading = false
	if err != nil {
		return Evaluation{}, fmt.Errorf("grade answer: %w", err)
	}
	s.results = append(s.results, Result{Question: s.viewOf(q), Answer: answer, Evaluation: grade})
	return grade, nil
}

// current returns the question waiting for an answer, if any.
func (s *Session) current() (Question, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.results) >= len(s.questions) {
		return Question{}, false
	}
	return s.questions[len(s.results)], true
}

// View returns a snapshot of the session.
func (s *Session) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := View{
		ID:      s.ID,
		Player:  s.Player,
		Index:   len(s.results),
		Total:   len(s.questions),
		Results: append([]Result{}, s.results...),
	}
	for _, r := range s.results {
		v.Score += r.Evaluation.Score
		v.MaxSoFar += r.Evaluation.MaxScore
	}
	if v.Index < v.Total {
		q := s.viewOf(s.questions[v.Index])
		v.Question = &q
	} else {
		v.Done = true
		sum := summarize(s.bank, s.results)
		v.Summary = &sum
	}
	return v
}

func summarize(bank *Bank, results []Result) Summary {
	sum := Summary{StudyNext: []string{}, Recommends: []string{}}
	type agg struct{ total, count int }
	byTopic := map[string]*agg{}
	for _, r := range results {
		sum.Score += r.Evaluation.Score
		sum.MaxScore += r.Evaluation.MaxScore
		a := byTopic[r.Question.Topic]
		if a == nil {
			a = &agg{}
			byTopic[r.Question.Topic] = a
		}
		a.total += r.Evaluation.Score
		a.count++
	}
	if sum.MaxScore > 0 {
		sum.Percent = int(math.Round(100 * float64(sum.Score) / float64(sum.MaxScore)))
	}
	switch {
	case sum.Percent >= 80:
		sum.Level = "Senior-ready"
	case sum.Percent >= 60:
		sum.Level = "Strong mid-level"
	case sum.Percent >= 40:
		sum.Level = "Getting there"
	default:
		sum.Level = "Keep practicing"
	}
	for _, t := range bank.Topics {
		a := byTopic[t.ID]
		if a == nil {
			continue
		}
		sum.Topics = append(sum.Topics, TopicScore{Topic: t.ID, Name: t.Name, Count: a.count,
			Average: math.Round(10*float64(a.total)/float64(a.count)) / 10})
	}
	if len(sum.Topics) > 1 {
		best, worst := sum.Topics[0], sum.Topics[0]
		for _, t := range sum.Topics[1:] {
			if t.Average > best.Average {
				best = t
			}
			if t.Average < worst.Average {
				worst = t
			}
		}
		if best.Average != worst.Average {
			sum.Strongest, sum.Weakest = best.Name, worst.Name
		}
	}
	// Study the gaps from the weakest answers first.
	sorted := slices.Clone(results)
	slices.SortStableFunc(sorted, func(a, b Result) int { return a.Evaluation.Score - b.Evaluation.Score })
	seenRef := map[string]bool{}
	for _, r := range sorted {
		if r.Evaluation.Score >= 8 {
			continue
		}
		for _, m := range r.Evaluation.Missing {
			if len(sum.StudyNext) < 5 {
				sum.StudyNext = append(sum.StudyNext, r.Question.TopicName+": "+m)
			}
		}
		if ref := r.Question.Reference; ref != "" && !seenRef[ref] {
			seenRef[ref] = true
			sum.Recommends = append(sum.Recommends, ref)
		}
	}
	return sum
}

// Store keeps sessions in memory and drops them after a TTL.
type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
	ttl      time.Duration
	limit    int
	now      func() time.Time
}

// NewStore returns a store that keeps at most limit sessions for ttl.
func NewStore(ttl time.Duration, limit int) *Store {
	return &Store{sessions: map[string]*Session{}, ttl: ttl, limit: limit, now: time.Now}
}

// Create starts a new session with questions from bank.
func (st *Store) Create(bank *Bank, player string, questions []Question) (*Session, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	s := &Session{ID: id, Player: player, bank: bank, created: st.now(), questions: questions}
	st.mu.Lock()
	defer st.mu.Unlock()
	st.pruneLocked()
	if len(st.sessions) >= st.limit {
		return nil, errors.New("too many interviews in progress, try again later")
	}
	st.sessions[id] = s
	return s, nil
}

// Get returns a live session by id.
func (st *Store) Get(id string) (*Session, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	s, ok := st.sessions[id]
	if ok && st.now().Sub(s.created) > st.ttl {
		delete(st.sessions, id)
		return nil, false
	}
	return s, ok
}

func (st *Store) pruneLocked() {
	for id, s := range st.sessions {
		if st.now().Sub(s.created) > st.ttl {
			delete(st.sessions, id)
		}
	}
}

var dontKnowPhrases = []string{"i don't know", "i dont know", "idk", "no idea", "not sure", "don't know", "dont know", "i have no idea", "pass", "skip", "help", "explain", "i'm stuck", "im stuck", "no clue"}

// IsDontKnow reports whether a short answer just says the player doesn't
// know, so the game explains instead of grading.
func IsDontKnow(answer string) bool {
	a := strings.ToLower(strings.TrimSpace(answer))
	a = strings.Trim(a, ".!? ")
	a = strings.ReplaceAll(a, "’", "'")
	if len(a) > 40 {
		return false
	}
	return slices.Contains(dontKnowPhrases, a)
}

func newID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("session id: %w", err)
	}
	return hex.EncodeToString(b), nil
}
