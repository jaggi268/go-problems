// Package interview runs a Go interview simulation: an interviewer asks
// questions from an editable JSON question bank, and an evaluator grades each
// answer with a score, strengths, gaps, a model answer, and a visual,
// step-by-step explanation.
package interview

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"
)

// Topic groups questions. Reference points the player at what to study.
type Topic struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Reference string `json:"reference"`
}

// KeyPoint is one idea a strong answer should cover. The rubric counts the
// point as covered when the answer mentions any keyword (case-insensitive).
type KeyPoint struct {
	Point    string   `json:"point"`
	Weight   int      `json:"weight"`
	Keywords []string `json:"keywords"`
}

// Diagram is a small picture of the problem, drawn as SVG by the page.
// A "flow" diagram places nodes on a grid (col, row) joined by edges.
// A "sequence" diagram has actors as columns and messages top to bottom.
type Diagram struct {
	Type     string  `json:"type"`
	Nodes    []Node  `json:"nodes,omitempty"`
	Edges    []Edge  `json:"edges,omitempty"`
	Actors   []Actor `json:"actors,omitempty"`
	Messages []Edge  `json:"messages,omitempty"`
	Caption  string  `json:"caption,omitempty"`
}

// Node is a box in a flow diagram. Kind picks its style: goroutine, channel,
// data, func, store or service.
type Node struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Col   int    `json:"col"`
	Row   int    `json:"row"`
}

// Actor is a column in a sequence diagram.
type Actor struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
}

// Edge is an arrow in a flow diagram or a message in a sequence diagram.
// Style "dashed" marks cancellation, failures or optional paths.
type Edge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
	Style string `json:"style,omitempty"`
}

// Explanation teaches the question step by step with a diagram.
type Explanation struct {
	Steps   []string `json:"steps"`
	Diagram *Diagram `json:"diagram,omitempty"`
}

// Question is a single interview prompt with its grading rubric.
type Question struct {
	ID          string      `json:"id"`
	Topic       string      `json:"-"`
	Level       string      `json:"level"`
	Prompt      string      `json:"prompt"`
	KeyPoints   []KeyPoint  `json:"keyPoints"`
	ModelAnswer string      `json:"modelAnswer"`
	FollowUp    string      `json:"followUp"`
	Explanation Explanation `json:"explanation"`
}

// topicFile is the JSON shape of one question file.
type topicFile struct {
	Topic     Topic      `json:"topic"`
	Questions []Question `json:"questions"`
}

// Bank is the loaded set of topics and questions.
type Bank struct {
	Topics    []Topic
	Questions []Question
}

//go:embed questions/*.json
var embeddedQuestions embed.FS

var defaultBank = sync.OnceValues(func() (*Bank, error) {
	return LoadBank(embeddedQuestions, "questions")
})

// DefaultBank returns the question bank compiled into the binary.
func DefaultBank() (*Bank, error) { return defaultBank() }

var validLevels = []string{"junior", "mid", "senior"}
var validKinds = []string{"goroutine", "channel", "data", "func", "store", "service"}

// LoadBank reads every *.json file in dir (sorted by name) from fsys. Each
// file holds one topic and its questions. It validates ids, levels, rubrics
// and diagrams, and reports the file and question for each problem.
func LoadBank(fsys fs.FS, dir string) (*Bank, error) {
	names, err := fs.Glob(fsys, path.Join(dir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list question files: %w", err)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no question files (*.json) in %s", dir)
	}
	sort.Strings(names)
	b := &Bank{}
	seenTopic := map[string]string{}
	seenQ := map[string]string{}
	var errs []error
	for _, name := range names {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		var tf topicFile
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&tf); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		t := tf.Topic
		if t.ID == "" || t.Name == "" {
			errs = append(errs, fmt.Errorf("%s: topic needs an id and a name", name))
			continue
		}
		if prev, ok := seenTopic[t.ID]; ok {
			errs = append(errs, fmt.Errorf("%s: topic %q already defined in %s", name, t.ID, prev))
			continue
		}
		seenTopic[t.ID] = name
		b.Topics = append(b.Topics, t)
		for _, q := range tf.Questions {
			q.Topic = t.ID
			if prev, ok := seenQ[q.ID]; ok {
				errs = append(errs, fmt.Errorf("%s: question %q already defined in %s", name, q.ID, prev))
				continue
			}
			seenQ[q.ID] = name
			for i := range q.KeyPoints {
				if q.KeyPoints[i].Weight <= 0 {
					q.KeyPoints[i].Weight = 1
				}
			}
			if err := validateQuestion(q); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
				continue
			}
			b.Questions = append(b.Questions, q)
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return b, nil
}

func validateQuestion(q Question) error {
	var problems []string
	if q.ID == "" {
		problems = append(problems, "missing id")
	}
	if !slices.Contains(validLevels, q.Level) {
		problems = append(problems, fmt.Sprintf("level %q must be one of %v", q.Level, validLevels))
	}
	if strings.TrimSpace(q.Prompt) == "" || strings.TrimSpace(q.ModelAnswer) == "" {
		problems = append(problems, "needs a prompt and a modelAnswer")
	}
	if len(q.KeyPoints) == 0 {
		problems = append(problems, "needs at least one keyPoint")
	}
	for _, p := range q.KeyPoints {
		if p.Point == "" || len(p.Keywords) == 0 {
			problems = append(problems, "every keyPoint needs a point and keywords")
			break
		}
	}
	if len(q.Explanation.Steps) == 0 {
		problems = append(problems, "explanation needs steps")
	}
	if d := q.Explanation.Diagram; d != nil {
		if err := validateDiagram(d); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("question %q: %s", q.ID, strings.Join(problems, "; "))
	}
	return nil
}

func validateDiagram(d *Diagram) error {
	ids := map[string]bool{}
	var links []Edge
	switch d.Type {
	case "flow":
		for _, n := range d.Nodes {
			if n.ID == "" || ids[n.ID] || n.Col < 0 || n.Row < 0 || n.Col > 7 || n.Row > 7 {
				return fmt.Errorf("diagram node %q: needs a unique id and col/row between 0 and 7", n.ID)
			}
			if !slices.Contains(validKinds, n.Kind) {
				return fmt.Errorf("diagram node %q: kind %q must be one of %v", n.ID, n.Kind, validKinds)
			}
			ids[n.ID] = true
		}
		links = d.Edges
	case "sequence":
		for _, a := range d.Actors {
			if a.ID == "" || ids[a.ID] || !slices.Contains(validKinds, a.Kind) {
				return fmt.Errorf("diagram actor %q: needs a unique id and a valid kind", a.ID)
			}
			ids[a.ID] = true
		}
		links = d.Messages
	default:
		return fmt.Errorf("diagram type %q must be flow or sequence", d.Type)
	}
	for _, e := range links {
		if !ids[e.From] || !ids[e.To] {
			return fmt.Errorf("diagram link %s → %s refers to an unknown id", e.From, e.To)
		}
	}
	return nil
}

// TopicByID returns the topic with the given id.
func (b *Bank) TopicByID(id string) (Topic, bool) {
	i := slices.IndexFunc(b.Topics, func(t Topic) bool { return t.ID == id })
	if i < 0 {
		return Topic{}, false
	}
	return b.Topics[i], true
}

// Question returns the question with the given id.
func (b *Bank) Question(id string) (Question, bool) {
	i := slices.IndexFunc(b.Questions, func(q Question) bool { return q.ID == id })
	if i < 0 {
		return Question{}, false
	}
	return b.Questions[i], true
}

// Pick returns up to count questions from the given topics (all topics when
// empty) and levels (all levels when empty), ordered by shuffle. It returns
// an error for unknown topics or when nothing matches.
func (b *Bank) Pick(topics, levels []string, count int, shuffle func([]Question)) ([]Question, error) {
	for _, t := range topics {
		if _, ok := b.TopicByID(t); !ok {
			return nil, fmt.Errorf("unknown topic %q", t)
		}
	}
	for _, l := range levels {
		if !slices.Contains(validLevels, l) {
			return nil, fmt.Errorf("unknown level %q", l)
		}
	}
	var pool []Question
	for _, q := range b.Questions {
		if (len(topics) == 0 || slices.Contains(topics, q.Topic)) && (len(levels) == 0 || slices.Contains(levels, q.Level)) {
			pool = append(pool, q)
		}
	}
	if len(pool) == 0 {
		return nil, errors.New("no questions match those topics and levels")
	}
	if shuffle != nil {
		shuffle(pool)
	}
	if count > 0 && count < len(pool) {
		pool = pool[:count]
	}
	return pool, nil
}
