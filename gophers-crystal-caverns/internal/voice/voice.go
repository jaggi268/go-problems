// Package voice reads text aloud with Kokoro, a natural-sounding voice model
// that runs on this computer through sherpa-onnx.
package voice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	maxText  = 2000 // characters per request
	maxClips = 64   // clips kept in memory
	heart    = "3"  // Kokoro's speaker ID for af_heart
)

// Speaker turns text into WAV audio.
type Speaker struct {
	engine, model string
	dict          dictionary
	busy          chan struct{} // one clip at a time: each uses most of the CPU

	mu    sync.Mutex
	clips map[string][]byte
	order []string
}

// DefaultDir is where the voice files are expected.
func DefaultDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "go-interview-voice")
}

// Open loads the voice installed in dir: the sherpa-onnx release in
// dir/engine and the Kokoro model in dir/model/kokoro-multi-lang-v1_0.
func Open(dir string) (*Speaker, error) {
	s := &Speaker{
		engine: filepath.Join(dir, "engine", "bin", "sherpa-onnx-offline-tts"),
		model:  filepath.Join(dir, "model", "kokoro-multi-lang-v1_0"),
		busy:   make(chan struct{}, 1),
		clips:  map[string][]byte{},
	}
	if runtime.GOOS == "windows" {
		s.engine += ".exe"
	}
	for _, path := range []string{s.engine, filepath.Join(s.model, "model.onnx"), filepath.Join(s.model, "voices.bin"), filepath.Join(s.model, "tokens.txt")} {
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("find voice files: %w", err)
		}
	}
	f, err := os.Open(filepath.Join(s.model, "lexicon-us-en.txt"))
	if err != nil {
		return nil, fmt.Errorf("open voice dictionary: %w", err)
	}
	defer f.Close()
	if s.dict, err = readDictionary(f); err != nil {
		return nil, fmt.Errorf("read voice dictionary: %w", err)
	}
	return s, nil
}

// Speak returns text as WAV audio. Recent clips are reused.
func (s *Speaker) Speak(ctx context.Context, text string) ([]byte, error) {
	if clip := s.cached(text); clip != nil {
		return clip, nil
	}
	select {
	case s.busy <- struct{}{}:
		defer func() { <-s.busy }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if clip := s.cached(text); clip != nil { // made while we waited
		return clip, nil
	}
	clip, err := s.generate(ctx, text)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clips[text] = clip
	if s.order = append(s.order, text); len(s.order) > maxClips {
		delete(s.clips, s.order[0])
		s.order = s.order[1:]
	}
	return clip, nil
}

func (s *Speaker) cached(text string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.clips[text]
}

func (s *Speaker) generate(ctx context.Context, text string) ([]byte, error) {
	spoken, lexicon := s.dict.prepare(text)
	if lexicon == "" {
		return nil, errors.New("nothing to say")
	}
	dir, err := os.MkdirTemp("", "interview-voice-")
	if err != nil {
		return nil, fmt.Errorf("make temporary folder: %w", err)
	}
	defer os.RemoveAll(dir)
	lexFile, wav := filepath.Join(dir, "lexicon.txt"), filepath.Join(dir, "speech.wav")
	if err := os.WriteFile(lexFile, []byte(lexicon), 0o600); err != nil {
		return nil, fmt.Errorf("write lexicon: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	// spoken holds only made-up words and punctuation, so it can't pass as a flag.
	out, err := exec.CommandContext(ctx, s.engine,
		"--kokoro-model="+filepath.Join(s.model, "model.onnx"),
		"--kokoro-voices="+filepath.Join(s.model, "voices.bin"),
		"--kokoro-tokens="+filepath.Join(s.model, "tokens.txt"),
		"--kokoro-lexicon="+lexFile,
		fmt.Sprintf("--num-threads=%d", min(8, runtime.NumCPU())),
		"--sid="+heart, "--output-filename="+wav, spoken).CombinedOutput()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("run voice engine: %w: %s", err, tail(out))
	}
	if strings.Contains(string(out), "OOV") {
		log.Printf("voice skipped a word in %q", text)
	}
	clip, err := os.ReadFile(wav)
	if err != nil {
		return nil, fmt.Errorf("read speech: %w: %s", err, tail(out))
	}
	return clip, nil
}

func tail(out []byte) string {
	return strings.TrimSpace(string(out[max(0, len(out)-300):]))
}

// Register mounts the voice API on mux. A nil Speaker reports itself as
// unavailable, and the page uses the browser's voice instead.
func (s *Speaker) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/voice", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"available": s != nil})
	})
	mux.HandleFunc("POST /api/voice", s.handle)
}

func (s *Speaker) handle(w http.ResponseWriter, r *http.Request) {
	if s == nil {
		http.Error(w, "voice is not installed", http.StatusServiceUnavailable)
		return
	}
	// Requiring JSON stops other websites from posting here without permission.
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		http.Error(w, "send JSON", http.StatusUnsupportedMediaType)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" || len([]rune(req.Text)) > maxText {
		http.Error(w, "send 1 to 2000 characters of text", http.StatusBadRequest)
		return
	}
	clip, err := s.Speak(r.Context(), req.Text)
	if err != nil {
		if r.Context().Err() == nil {
			log.Printf("voice: %v", err)
		}
		http.Error(w, "could not generate speech", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	_, _ = w.Write(clip) // the client may have gone; nothing to do
}
