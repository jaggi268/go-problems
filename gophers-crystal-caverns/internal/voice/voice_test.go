package voice

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"archive-rescue-go-ops/internal/interview"
)

var small = dictionary{
	"error": "ˈ ɛ ɹ ə ɹ", "result": "ɹ ə z ˈ ʌ l t", "query": "k w ˈ ɪ ɹ i", "leader": "l ˈ i d ə ɹ",
	"board": "b ˈ ɔ ɹ d", "wait": "w ˈ A t", "group": "ɡ ɹ ˈ u p", "twenty": "t w ˈ ɛ n t i", "three": "θ ɹ ˈ i",
	"stop": "s t ˈ ɑ p", "cache": "k ˈ æ ʃ",
}

func TestWord(t *testing.T) {
	for word, want := range map[string]string{
		"errors":       "ˈ ɛ ɹ ə ɹ z",
		"results":      "ɹ ə z ˈ ʌ l t s",
		"queries":      "k w ˈ ɪ ɹ i z",
		"cache's":      "k ˈ æ ʃ ᵻ z",
		"stopped":      "s t ˈ ɑ p t",
		"Goroutines":   "ɡ ˌ O ɹ u t ˈ i n z",
		"leaderboard":  "l ˈ i d ə ɹ b ˈ ɔ ɹ d",
		"WaitGroup":    "w ˈ A t|ɡ ɹ ˈ u p",
		"RWMutex":      "ˈ ɑ ɹ|d ˈ ʌ b ᵊ l j u|m j ˈ u t ˌ ɛ k s",
		"API":          "ˈ A|p ˈ i|ˈ I",
		"DNS":          "d ˈ i|ˈ ɛ n|ˈ ɛ s",
		"AWS":          "ˈ A|d ˈ ʌ b ᵊ l j u|ˈ ɛ s",
		"URLs":         "j ˈ u|ˈ ɑ ɹ|ˈ ɛ l z",
		"23":           "t w ˈ ɛ n t i|θ ɹ ˈ i",
		"GracefulXqzt": "", // only has to produce something
	} {
		got := strings.Join(small.word(word), "|")
		if got == "" || (want != "" && got != want) {
			t.Errorf("word(%q) = %q, want %q", word, got, want)
		}
	}
}

func TestPrepareIsSafeToPassAsArgument(t *testing.T) {
	spoken, _ := small.prepare(`--sid=9 "x" <-ch; $(rm) 日本`)
	if strings.Trim(spoken, "abcdefghijklmnopqrstuvwxyz .,?!;:") != "" {
		t.Errorf("unexpected characters in %q", spoken)
	}
}

func TestHandler(t *testing.T) {
	for _, tt := range []struct {
		name, contentType, body string
		speaker                 *Speaker
		want                    int
	}{
		{"not installed", "application/json", `{"text":"hi"}`, nil, http.StatusServiceUnavailable},
		{"not JSON", "text/plain", `{"text":"hi"}`, &Speaker{}, http.StatusUnsupportedMediaType},
		{"empty", "application/json", `{"text":" "}`, &Speaker{}, http.StatusBadRequest},
		{"too long", "application/json", `{"text":"` + strings.Repeat("a", maxText+1) + `"}`, &Speaker{}, http.StatusBadRequest},
		{"cached clip", "application/json", `{"text":"hi"}`, &Speaker{clips: map[string][]byte{"hi": []byte("RIFF")}}, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			tt.speaker.Register(mux)
			req := httptest.NewRequest(http.MethodPost, "/api/voice", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Errorf("status = %d, want %d", res.Code, tt.want)
			}
		})
	}
}

// TestInstalledVoice needs the voice files, so it is skipped without them.
func TestInstalledVoice(t *testing.T) {
	s, err := Open(DefaultDir())
	if err != nil {
		t.Skip("voice not installed: ", err)
	}
	tokens, err := os.ReadFile(filepath.Join(s.model, "tokens.txt"))
	if err != nil {
		t.Fatal(err)
	}
	valid := map[string]bool{}
	for _, line := range strings.Split(string(tokens), "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			valid[f[0]] = true
		}
	}
	bank, err := interview.DefaultBank()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range bank.Questions {
		for _, w := range pieces.FindAllString(q.Prompt+" "+q.FollowUp, -1) {
			if strings.Contains(".,?!;:", w) {
				continue
			}
			ph := s.dict.word(w)
			if len(ph) == 0 {
				t.Errorf("%s: no pronunciation for %q", q.ID, w)
			}
			for _, p := range strings.Fields(strings.Join(ph, " ")) {
				if !valid[p] {
					t.Errorf("%s: %q uses unknown sound %q", q.ID, w, p)
				}
			}
			if testing.Verbose() && s.dict[strings.ToLower(w)] == "" {
				t.Logf("%s => %s", w, strings.Join(ph, " | "))
			}
		}
	}
	clip, err := s.Speak(t.Context(), "How does a mutex protect a struct shared by goroutines?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(clip), "RIFF") || len(clip) < 48_000 {
		t.Errorf("got %d bytes, want at least a second of WAV audio", len(clip))
	}
}
