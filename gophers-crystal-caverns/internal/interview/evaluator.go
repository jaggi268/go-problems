package interview

import (
	"context"
	"math"
	"strings"
	"unicode"
)

// Evaluation is the grade for one answer.
type Evaluation struct {
	Score       int      `json:"score"`
	MaxScore    int      `json:"maxScore"`
	Verdict     string   `json:"verdict"`
	Strengths   []string `json:"strengths"`
	Missing     []string `json:"missing"`
	ModelAnswer string   `json:"modelAnswer"`
	FollowUp    string   `json:"followUp"`
	GradedBy    string   `json:"gradedBy"`
	Note        string   `json:"note,omitempty"`
	// Tip is the local model's short coaching note for this answer.
	Tip string `json:"tip,omitempty"`
	// Explanation is the step-by-step walkthrough with a diagram. The page
	// opens it automatically when the score is low or the player skipped.
	Explanation *Explanation `json:"explanation,omitempty"`
}

func explanationOf(q Question) *Explanation {
	e := q.Explanation
	return &e
}

// MaxScore is the top score for a single answer.
const MaxScore = 10

// Evaluator grades a candidate's answer to a question.
type Evaluator interface {
	Evaluate(ctx context.Context, q Question, answer string) (Evaluation, error)
	// Name describes the evaluator for the player, e.g. "local model phi4-mini".
	Name() string
}

// RubricEvaluator grades offline by checking which key points an answer
// covers. It is deterministic and is the fallback when no model is running.
type RubricEvaluator struct{}

var _ Evaluator = RubricEvaluator{}

// Name implements Evaluator.
func (RubricEvaluator) Name() string { return "rubric" }

// Evaluate implements Evaluator.
func (RubricEvaluator) Evaluate(_ context.Context, q Question, answer string) (Evaluation, error) {
	text := strings.ToLower(answer)
	var hit, total int
	ev := Evaluation{MaxScore: MaxScore, ModelAnswer: q.ModelAnswer, FollowUp: q.FollowUp, GradedBy: "rubric", Explanation: explanationOf(q)}
	for _, p := range q.KeyPoints {
		total += p.Weight
		if coversPoint(text, p) {
			hit += p.Weight
			ev.Strengths = append(ev.Strengths, p.Point)
		} else {
			ev.Missing = append(ev.Missing, p.Point)
		}
	}
	if total > 0 {
		ev.Score = int(math.Round(float64(MaxScore*hit) / float64(total)))
	}
	// A keyword list is not an explanation: cap very short answers.
	if words := len(strings.Fields(answer)); words < 12 && ev.Score > 4 {
		ev.Score = 4
		ev.Note = "Short answer: explain the why, not just the keywords."
	}
	ev.Verdict = verdict(ev.Score)
	return ev, nil
}

func coversPoint(lowerAnswer string, p KeyPoint) bool {
	for _, k := range p.Keywords {
		if containsWord(lowerAnswer, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// containsWord reports whether kw occurs in s starting at a word boundary, so
// "ci" matches "run it in ci" but not "special". Keywords that start with a
// symbol (like "-race" or "%w") match anywhere.
func containsWord(s, kw string) bool {
	if kw == "" {
		return false
	}
	first := []rune(kw)[0]
	needBoundary := unicode.IsLetter(first) || unicode.IsDigit(first)
	for i := 0; i < len(s); {
		j := strings.Index(s[i:], kw)
		if j < 0 {
			return false
		}
		pos := i + j
		if !needBoundary || pos == 0 {
			return true
		}
		prev := []rune(s[:pos])
		r := prev[len(prev)-1]
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return true
		}
		i = pos + len(kw)
	}
	return false
}

func verdict(score int) string {
	switch {
	case score >= 9:
		return "Excellent: senior-level answer"
	case score >= 7:
		return "Strong: a few details to add"
	case score >= 5:
		return "Fair: right direction, key points missing"
	case score >= 3:
		return "Weak: review this topic"
	default:
		return "Not yet: study the model answer"
	}
}
