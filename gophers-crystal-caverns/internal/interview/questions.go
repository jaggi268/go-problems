// Package interview runs a Go interview simulation: an interviewer asks
// questions drawn from the project's golang-pro skill, and an evaluator grades
// each answer with a score, strengths, gaps and a model answer.
package interview

import (
	"fmt"
	"slices"
	"strings"
)

// Topic groups questions by the golang-pro skill reference they come from.
type Topic struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	SkillRef string `json:"skillRef"`
}

// KeyPoint is one idea a strong answer should cover. An answer covers the
// point when it mentions any of the keywords (case-insensitive).
type KeyPoint struct {
	Point    string   `json:"point"`
	Keywords []string `json:"-"`
	Weight   int      `json:"-"`
}

// Question is a single interview prompt with its grading rubric.
type Question struct {
	ID          string     `json:"id"`
	Topic       string     `json:"topic"`
	Level       string     `json:"level"`
	Prompt      string     `json:"prompt"`
	KeyPoints   []KeyPoint `json:"-"`
	ModelAnswer string     `json:"-"`
	FollowUp    string     `json:"-"`
}

// Topics lists the interview topics, mapped to the golang-pro skill files.
var Topics = []Topic{
	{ID: "concurrency", Name: "Concurrency", SkillRef: ".agents/skills/golang-pro/references/concurrency.md"},
	{ID: "interfaces", Name: "Interfaces", SkillRef: ".agents/skills/golang-pro/references/interfaces.md"},
	{ID: "generics", Name: "Generics", SkillRef: ".agents/skills/golang-pro/references/generics.md"},
	{ID: "testing", Name: "Testing", SkillRef: ".agents/skills/golang-pro/references/testing.md"},
	{ID: "project-structure", Name: "Project structure", SkillRef: ".agents/skills/golang-pro/references/project-structure.md"},
	{ID: "errors-context", Name: "Errors, context and shutdown", SkillRef: ".agents/skills/golang-pro/SKILL.md"},
}

// TopicByID returns the topic with the given id.
func TopicByID(id string) (Topic, bool) {
	i := slices.IndexFunc(Topics, func(t Topic) bool { return t.ID == id })
	if i < 0 {
		return Topic{}, false
	}
	return Topics[i], true
}

func kp(point string, weight int, keywords ...string) KeyPoint {
	return KeyPoint{Point: point, Keywords: keywords, Weight: weight}
}

// Bank is the full question bank.
var Bank = []Question{
	// Concurrency
	{
		ID: "conc-channels", Topic: "concurrency", Level: "mid",
		Prompt: "What is the difference between a buffered and an unbuffered channel, and when would you choose each?",
		KeyPoints: []KeyPoint{
			kp("An unbuffered send blocks until a receiver takes the value, so it synchronizes both goroutines", 3, "synchron", "rendezvous", "handoff", "hand-off", "until a receiver", "until the receiver", "both ready", "blocks until"),
			kp("A buffered channel holds up to its capacity, so sends only block when it is full", 3, "capacity", "until full", "when full", "is full", "queue", "decouple"),
			kp("Receives block on an empty channel", 1, "empty"),
			kp("Use a bounded buffer for bursts or backpressure, not to hide a design problem", 2, "backpressure", "burst", "bound", "throttl", "rate"),
		},
		ModelAnswer: "An unbuffered channel is a synchronization point: the send blocks until a receiver takes the value, so it doubles as a signal that the handoff happened. A buffered channel decouples sender and receiver up to its capacity; sends block only when the buffer is full and receives block when it is empty. Use unbuffered channels when you want a guarantee of handoff, and a small, deliberately sized buffer to absorb bursts or apply backpressure, for example a job queue sized to the worker count. A buffer should never be used to paper over a deadlock.",
		FollowUp:    "What happens if you close a buffered channel that still holds values?",
	},
	{
		ID: "conc-leaks", Topic: "concurrency", Level: "senior",
		Prompt: "How do you prevent goroutine leaks? Walk me through a worker that must stop cleanly.",
		KeyPoints: []KeyPoint{
			kp("Give every goroutine a way to stop, usually a context that is cancelled", 3, "context", "ctx.done", "cancel"),
			kp("Select on ctx.Done() alongside the work channel", 2, "select"),
			kp("The owner or sender closes the channel so range loops end", 2, "close", "owner", "sender"),
			kp("Wait for goroutines with a WaitGroup or errgroup before returning", 2, "waitgroup", "wg.wait", "errgroup", "wait for"),
			kp("Make sure no send can block forever, for example with a buffered result channel", 1, "block forever", "buffered", "never block", "leak"),
		},
		ModelAnswer: "Every goroutine needs a clear exit. I pass a context.Context and have the worker select on both ctx.Done() and its jobs channel, returning when the context is cancelled or the channel is closed. The producer owns the jobs channel and closes it when done, so a range loop ends. The caller waits with a sync.WaitGroup or errgroup before returning, so nothing outlives the function. Result or error channels are buffered (or read until close) so a worker never blocks forever on a send nobody will receive. I also run tests with -race and check goroutine counts in long-running services.",
		FollowUp:    "How would you detect a goroutine leak in production?",
	},
	{
		ID: "conc-pool", Topic: "concurrency", Level: "senior",
		Prompt: "Design a bounded worker pool that processes jobs and stops everything on the first error.",
		KeyPoints: []KeyPoint{
			kp("Start a fixed number of workers to bound concurrency", 3, "fixed", "bounded", "n workers", "number of workers", "semaphore", "limit", "setlimit"),
			kp("Feed jobs through a channel, ideally typed as receive-only in the workers", 2, "<-chan", "jobs channel", "directional", "receive-only", "job channel"),
			kp("The first error cancels a shared context so other workers stop", 3, "errgroup", "cancel", "first error"),
			kp("Collect results through a channel (fan-in) and close it after all workers finish", 2, "results", "fan-in", "fan in", "close", "wait"),
		},
		ModelAnswer: "I create a context with cancel (or use errgroup.WithContext), start N workers that each range over a receive-only jobs channel, and have the producer close that channel when all jobs are sent. Each worker selects on ctx.Done() so it stops as soon as anything fails. The first worker to hit an error returns it; errgroup records only that first error and cancels the context, so the rest stop. Results go out on a channel that is closed after g.Wait() returns. N is sized to the bottleneck (CPU or downstream limits) and errors are wrapped with %w so the caller sees which job failed.",
		FollowUp:    "How would you add a per-job timeout without cancelling the whole pool?",
	},
	{
		ID: "conc-mutex", Topic: "concurrency", Level: "mid",
		Prompt: "When would you use a sync.Mutex instead of a channel, and what does sync.RWMutex add?",
		KeyPoints: []KeyPoint{
			kp("A mutex protects shared state inside a critical section", 3, "shared state", "protect", "critical section", "guard"),
			kp("Channels fit passing ownership of data or coordinating work between goroutines", 3, "ownership", "communicat", "pass data", "passing data", "coordinat"),
			kp("RWMutex lets many readers hold the lock at once while writers get exclusive access", 2, "reader", "rlock", "read-heavy", "read heavy"),
			kp("Verify with the race detector", 1, "-race", "race detector", "data race"),
		},
		ModelAnswer: "Use a mutex when several goroutines touch the same state, like a cache map or a counter, and you just need to make each access safe; keep the critical section small and use defer Unlock. Use channels when you are transferring ownership of data or orchestrating work, following 'share memory by communicating'. sync.RWMutex allows many concurrent readers (RLock) and one exclusive writer, which helps read-heavy workloads, though it has more overhead than a plain Mutex when contention is low. Either way I confirm correctness with go test -race.",
		FollowUp:    "When would sync/atomic be better than both?",
	},
	{
		ID: "conc-pipeline", Topic: "concurrency", Level: "senior",
		Prompt: "Explain a pipeline with fan-out and fan-in. How is cancellation propagated through it?",
		KeyPoints: []KeyPoint{
			kp("Stages are goroutines connected by channels, each reading input and writing output", 2, "stage", "connected by channels", "output channel"),
			kp("Fan-out: several goroutines read from the same channel to parallelize a slow stage", 2, "fan-out", "fan out", "multiple goroutines", "several workers"),
			kp("Fan-in: merge several channels into one", 2, "fan-in", "fan in", "merge", "multiplex"),
			kp("Pass a context or done channel into every stage so all stages stop together", 3, "context", "done channel", "cancel", "ctx"),
			kp("Each stage closes its output when it finishes", 1, "close"),
		},
		ModelAnswer: "A pipeline is a series of stages, each a goroutine that reads from an inbound channel, does work, and writes to an outbound channel it owns and closes when finished. Fan-out starts several goroutines reading the same inbound channel to parallelize an expensive stage; fan-in merges their outputs into one channel using a WaitGroup that closes the merged channel once all inputs are done. Every stage takes the same context and selects on ctx.Done() for both sends and receives, so when the consumer stops early or an error cancels the context, all stages exit and nothing leaks.",
		FollowUp:    "How do you keep output order when you fan out?",
	},

	// Interfaces
	{
		ID: "iface-accept", Topic: "interfaces", Level: "mid",
		Prompt: "What does 'accept interfaces, return structs' mean, and why is it idiomatic Go?",
		KeyPoints: []KeyPoint{
			kp("Functions take small interfaces describing only the behavior they need", 3, "accept interface", "parameter", "small interface", "only the methods", "behavior"),
			kp("Constructors return concrete types so callers get the full API", 2, "concrete", "return struct", "return a struct", "return structs"),
			kp("This decouples code and makes it easy to test with fakes", 2, "mock", "fake", "test", "decoupl"),
			kp("Interfaces are defined by the consumer, where they are used", 2, "consumer", "where they are used", "caller", "user of"),
		},
		ModelAnswer: "Functions should depend on the smallest interface that describes what they use, for example an io.Reader rather than *os.File, which keeps them flexible and easy to test with fakes. Constructors should return concrete types, so callers get the whole API and the package can add methods without breaking anyone. Because Go interfaces are satisfied implicitly, the consumer defines the interface next to the code that needs it instead of the producer exporting a big one up front.",
		FollowUp:    "When is it fine to return an interface?",
	},
	{
		ID: "iface-satisfy", Topic: "interfaces", Level: "mid",
		Prompt: "How are interfaces satisfied in Go, and how do you check at compile time that a type implements one?",
		KeyPoints: []KeyPoint{
			kp("Satisfaction is implicit: a type implements an interface by having its methods", 3, "implicit", "no implements", "method set", "has the methods", "duck"),
			kp("Use a compile-time assertion such as var _ Iface = (*T)(nil)", 3, "var _", "(*t)(nil)", "compile-time", "compile time"),
			kp("Pointer receivers mean only *T, not T, satisfies the interface", 2, "pointer receiver", "value receiver", "method set", "*t"),
		},
		ModelAnswer: "Go interfaces are satisfied implicitly: any type whose method set contains all the interface's methods implements it, with no implements keyword. To catch mistakes at compile time, add `var _ io.Writer = (*MyWriter)(nil)` next to the type. Watch the method set: if the methods have pointer receivers, only *MyWriter satisfies the interface, so passing a MyWriter value fails to compile.",
		FollowUp:    "Why does a value of type T sometimes not satisfy an interface that *T does?",
	},
	{
		ID: "iface-options", Topic: "interfaces", Level: "senior",
		Prompt: "Explain the functional options pattern. When would you use it?",
		KeyPoints: []KeyPoint{
			kp("An option is a function that modifies the config, like type Option func(*Server)", 3, "func(*", "option func", "closure", "type option"),
			kp("The constructor takes a variadic list of options", 2, "variadic", "...option", "opts ..."),
			kp("Sensible defaults, with options only overriding what the caller needs", 2, "default", "optional"),
			kp("New options can be added later without breaking callers", 2, "backward", "extensib", "without breaking", "compatib"),
		},
		ModelAnswer: "You define `type Option func(*Server)` and helpers like `WithTimeout(d time.Duration) Option` that return closures setting a field. `NewServer(addr string, opts ...Option)` starts from sensible defaults and applies each option in order. It keeps the common call short, documents each knob as a named function, and lets you add options later without breaking existing callers. I use it for libraries and clients with many optional settings; for two or three required values a plain struct or parameters is simpler.",
		FollowUp:    "How would you let an option return an error?",
	},
	{
		ID: "iface-nil", Topic: "interfaces", Level: "senior",
		Prompt: "What is the nil interface gotcha in Go, and how do you avoid it?",
		KeyPoints: []KeyPoint{
			kp("An interface value holds a dynamic type and a value", 3, "type and value", "dynamic type", "two words", "type and a value", "(type, value)"),
			kp("A typed nil pointer stored in an interface is not equal to nil", 3, "typed nil", "not nil", "!= nil", "non-nil"),
			kp("Return a literal nil for error results instead of a nil concrete pointer", 2, "return nil", "explicit nil", "error interface"),
		},
		ModelAnswer: "An interface value is a pair of dynamic type and value, and it is only nil when both are nil. If a function returns a nil *MyError as an error, the interface holds (type=*MyError, value=nil), so `err != nil` is true and callers think it failed. Avoid it by returning a literal `nil` for the error result and by keeping the concrete pointer in a local variable until you know it is non-nil.",
		FollowUp:    "How would you write a test that catches this?",
	},
	{
		ID: "iface-assert", Topic: "interfaces", Level: "mid",
		Prompt: "Type assertion vs type switch: when do you use each, and how do you use them safely?",
		KeyPoints: []KeyPoint{
			kp("Use the comma-ok form v, ok := x.(T) to avoid a panic", 3, "comma ok", "comma-ok", ", ok", "ok :="),
			kp("A single-value assertion panics when the type is wrong", 2, "panic"),
			kp("A type switch handles several possible types cleanly", 2, ".(type)", "type switch"),
			kp("For errors prefer errors.As over asserting directly", 2, "errors.as"),
		},
		ModelAnswer: "A type assertion `v := x.(T)` extracts a concrete type but panics if x holds something else, so in normal code I use the comma-ok form `v, ok := x.(T)`. When there are several possibilities, a type switch `switch v := x.(type)` is clearer and gives v the right type in each case. For errors I use errors.As, which also unwraps wrapped errors, instead of asserting on the error value directly.",
		FollowUp:    "How would you check whether a value implements an optional interface, like io.WriterTo?",
	},

	// Generics
	{
		ID: "gen-when", Topic: "generics", Level: "mid",
		Prompt: "When should you reach for generics instead of interfaces?",
		KeyPoints: []KeyPoint{
			kp("Generics fit the same algorithm or data structure over many types", 3, "data structure", "container", "algorithm", "slice", "map", "same logic", "same code"),
			kp("They keep type safety without any/interface{} and type assertions", 3, "type safe", "type-safe", "any", "interface{}", "assertion", "cast"),
			kp("Interfaces remain the tool for abstracting behavior (methods)", 2, "behavior", "behaviour", "method"),
			kp("Avoid generics when plain code is simpler", 1, "overuse", "simpl", "premature", "don't need", "only when"),
		},
		ModelAnswer: "Use generics when you write the same logic for many element types, such as containers, slice and map helpers, or channel utilities, and want compile-time type safety instead of any plus type assertions. Use interfaces when what varies is behavior, when callers provide methods like Read or ServeHTTP. A good rule is to start with concrete code and introduce a type parameter only when you find yourself duplicating it for a second type.",
		FollowUp:    "What does the standard slices package give you here?",
	},
	{
		ID: "gen-constraints", Topic: "generics", Level: "senior",
		Prompt: "Explain type constraints in Go, including comparable, union constraints and the ~ tilde.",
		KeyPoints: []KeyPoint{
			kp("A constraint is an interface that limits which types a type parameter accepts", 3, "interface", "constraint"),
			kp("comparable allows == and use as map keys", 2, "comparable", "==", "map key"),
			kp("Union constraints list allowed types with |", 2, "union", "|"),
			kp("~T also accepts types whose underlying type is T", 2, "~", "underlying"),
		},
		ModelAnswer: "A type parameter's constraint is an interface that defines what the type can do. `any` allows everything, `comparable` allows types that support == and can be map keys. Constraint interfaces can contain type sets: a union like `int | int64 | float64` restricts to those types so you can use operators like +. The tilde `~int` widens that to any type whose underlying type is int, such as `type Celsius int`. cmp.Ordered in the standard library is an example built this way.",
		FollowUp:    "Why can't you use a union constraint as a regular variable type?",
	},
	{
		ID: "gen-map", Topic: "generics", Level: "mid",
		Prompt: "Describe how you would write a generic Map function over slices. What does type inference do for you?",
		KeyPoints: []KeyPoint{
			kp("Signature with two type parameters, like func Map[T, U any](s []T, f func(T) U) []U", 3, "[t, u any]", "[t,u any]", "type parameter", "func map["),
			kp("Type inference works out T and U from the arguments, so callers don't write them", 3, "infer"),
			kp("Preallocate the result slice with make and the input length", 2, "make(", "prealloc", "capacity", "len(s)"),
		},
		ModelAnswer: "`func Map[T, U any](s []T, f func(T) U) []U { out := make([]U, 0, len(s)); for _, v := range s { out = append(out, f(v)) }; return out }`. Because the compiler infers T and U from the slice and the function argument, callers just write `Map(ids, strconv.Itoa)`. Preallocating with the input length avoids repeated growth. For common operations I would first check the slices and maps packages before writing my own.",
		FollowUp:    "How would you write a generic Filter that avoids allocating when nothing is removed?",
	},

	// Testing
	{
		ID: "test-table", Topic: "testing", Level: "mid",
		Prompt: "What are table-driven tests, and why are they the preferred style in Go?",
		KeyPoints: []KeyPoint{
			kp("A slice of test cases (struct with name, input, expected) looped over", 3, "table", "slice of", "cases", "struct"),
			kp("Each case runs as a subtest with t.Run and a name", 3, "t.run", "subtest", "sub-test"),
			kp("Adding cases is cheap and failures show which case broke", 2, "add a case", "add case", "new case", "name", "readab"),
			kp("Subtests can run with t.Parallel", 1, "t.parallel", "parallel"),
		},
		ModelAnswer: "A table-driven test declares a slice of structs, each with a name, inputs and expected output, then loops over it calling t.Run(tt.name, ...) so each case is its own subtest. Adding a case is one line, the failure message names the case, and you can run one with -run 'TestX/case_name'. Subtests can call t.Parallel() when cases are independent. It keeps tests compact and pushes you to think about edge cases as rows.",
		FollowUp:    "What do you need to watch for when combining t.Parallel with a loop variable in older Go versions?",
	},
	{
		ID: "test-deps", Topic: "testing", Level: "senior",
		Prompt: "How do you test code that depends on a database or an external HTTP service?",
		KeyPoints: []KeyPoint{
			kp("Depend on a small interface and inject a fake or stub in unit tests", 3, "interface", "fake", "mock", "stub", "inject"),
			kp("Use net/http/httptest for HTTP servers and clients", 3, "httptest"),
			kp("Keep real-dependency integration tests separate with build tags or -short", 2, "build tag", "-short", "integration", "testcontainers", "docker"),
		},
		ModelAnswer: "In unit tests the code depends on a small interface, like a UserStore, and I inject an in-memory fake, so tests are fast and deterministic. For HTTP clients, httptest.NewServer gives a real server with canned responses; for handlers, httptest.NewRecorder captures the response. Real database or service tests live in separate integration tests, gated by a build tag or testing.Short(), often running against a container in CI.",
		FollowUp:    "What are the risks of mocking too much?",
	},
	{
		ID: "test-bench", Topic: "testing", Level: "senior",
		Prompt: "How do you write and read a Go benchmark, including allocations?",
		KeyPoints: []KeyPoint{
			kp("func BenchmarkX(b *testing.B) looping b.N times or using b.Loop", 3, "b.n", "b.loop", "benchmark", "testing.b"),
			kp("Measure allocations with -benchmem or b.ReportAllocs", 3, "benchmem", "reportallocs", "allocs", "allocation"),
			kp("Exclude setup with b.ResetTimer", 1, "resettimer", "reset timer"),
			kp("Compare runs statistically with benchstat", 2, "benchstat", "compare", "-count"),
		},
		ModelAnswer: "A benchmark is `func BenchmarkParse(b *testing.B)` whose body runs the code in `for b.Loop()` (or `for i := 0; i < b.N; i++` in older code). Run it with `go test -bench=. -benchmem` to see ns/op, B/op and allocs/op, or call b.ReportAllocs(). Do expensive setup before b.ResetTimer(). To claim an improvement, run with -count=10 before and after and compare with benchstat so noise doesn't fool you.",
		FollowUp:    "How do you stop the compiler from optimizing away the code you are benchmarking?",
	},
	{
		ID: "test-fuzz", Topic: "testing", Level: "senior",
		Prompt: "What is fuzzing in Go, and what kind of bugs does it find?",
		KeyPoints: []KeyPoint{
			kp("Fuzz tests are func FuzzX(f *testing.F) with seeds from f.Add and a body in f.Fuzz", 3, "f.fuzz", "f.add", "testing.f", "seed"),
			kp("The engine mutates inputs to find edge cases, panics and crashes", 3, "edge case", "panic", "crash", "unexpected input", "random input", "mutat"),
			kp("Run with go test -fuzz", 1, "-fuzz"),
			kp("Failing inputs are saved under testdata and replayed as regular tests", 2, "testdata", "corpus", "regression"),
		},
		ModelAnswer: "Go has native fuzzing: `func FuzzParse(f *testing.F)` adds seed inputs with f.Add and checks a property in f.Fuzz(func(t *testing.T, in string) {...}). `go test -fuzz=FuzzParse` mutates inputs looking for panics, crashes or broken invariants such as round-trip encode/decode mismatches. Any failing input is written to testdata/fuzz and then runs as a normal regression test with plain go test. It is great for parsers, decoders and anything handling untrusted input.",
		FollowUp:    "What property would you fuzz for a JSON encoder and decoder pair?",
	},
	{
		ID: "test-race", Topic: "testing", Level: "mid",
		Prompt: "How does the race detector work, and when should you run it?",
		KeyPoints: []KeyPoint{
			kp("Enable it with the -race flag on go test, build or run", 2, "-race"),
			kp("It instruments memory access at runtime and reports unsynchronized concurrent access", 3, "runtime", "instrument", "concurrent access", "unsynchronized", "data race"),
			kp("It only finds races on code paths that actually execute", 3, "execut", "only finds", "only detect", "coverage", "paths"),
			kp("Run it in CI and in tests of concurrent code", 1, "ci", "pipeline"),
		},
		ModelAnswer: "The race detector is enabled with -race. It instruments every memory access at runtime and reports when two goroutines access the same memory without synchronization and at least one is a write. It has no false positives, but it only finds races on paths that actually run, so it is only as good as your tests' coverage of concurrent code. It slows code down several times, so I always run go test -race in CI and occasionally in a staging build.",
		FollowUp:    "Why doesn't a clean -race run prove your code is race-free?",
	},

	// Project structure
	{
		ID: "proj-internal", Topic: "project-structure", Level: "mid",
		Prompt: "What is the internal/ directory for in a Go module, and how does it relate to cmd/?",
		KeyPoints: []KeyPoint{
			kp("Packages under internal/ can only be imported from within the parent tree", 3, "import", "only", "parent", "restrict", "outside"),
			kp("It hides implementation details so you can change them freely", 2, "private", "hide", "implementation", "encapsulat", "freely"),
			kp("cmd/ holds one main package per binary", 2, "cmd/", "binary", "main package"),
		},
		ModelAnswer: "The Go toolchain only allows packages under a directory named internal to be imported by code rooted at internal's parent, so it is enforced privacy for implementation details you want to refactor freely. cmd/<name> holds small main packages, one per binary, that wire up those internal packages. This project does exactly that with internal/workerpool and internal/interview.",
		FollowUp:    "What is the debate around a top-level pkg/ directory?",
	},
	{
		ID: "proj-modules", Topic: "project-structure", Level: "mid",
		Prompt: "Explain go.mod and go.sum, and how you upgrade a dependency safely.",
		KeyPoints: []KeyPoint{
			kp("go.mod declares the module path, Go version and required modules", 3, "module path", "require", "go version", "module name"),
			kp("go.sum stores checksums to verify module contents", 3, "checksum", "hash", "integrity", "verify"),
			kp("Upgrade with go get module@version then go mod tidy", 2, "go get", "@", "tidy"),
			kp("Run tests and vulnerability checks after upgrading", 1, "test", "govulncheck", "vuln"),
		},
		ModelAnswer: "go.mod names the module path, the Go version and the minimum versions of required modules (Go uses minimal version selection). go.sum records cryptographic checksums of each module version so builds are verifiable and tamper-evident. To upgrade, run `go get example.com/lib@v1.4.2` (or @latest), then `go mod tidy`, review the diff, and run `go test ./...`, `go vet` and govulncheck before merging.",
		FollowUp:    "What is minimal version selection and why does Go use it?",
	},
	{
		ID: "proj-config", Topic: "project-structure", Level: "senior",
		Prompt: "How do you handle configuration in a Go service?",
		KeyPoints: []KeyPoint{
			kp("Read from environment variables and/or flags", 3, "env", "environment", "flag"),
			kp("Load into a typed config struct and validate it at startup", 3, "struct", "validat", "startup", "fail fast"),
			kp("Never hardcode secrets; use a secret store or injected env", 2, "hardcod", "secret"),
			kp("Use functional options for library configuration", 1, "option"),
		},
		ModelAnswer: "I load configuration once at startup into a typed Config struct from environment variables (twelve-factor style) and flags, apply defaults, and validate it, failing fast with a clear error if something is missing. The struct is then passed explicitly to components instead of read from globals. Secrets come from the environment or a secret manager, never from code or the repo. Libraries take functional options instead of reading env themselves.",
		FollowUp:    "How would you reload configuration without restarting?",
	},

	// Errors, context and shutdown
	{
		ID: "err-wrap", Topic: "errors-context", Level: "mid",
		Prompt: "How should errors be wrapped and inspected in Go?",
		KeyPoints: []KeyPoint{
			kp("Wrap with fmt.Errorf and %w to add context while keeping the cause", 3, "%w", "wrap"),
			kp("Check sentinel errors with errors.Is", 2, "errors.is", "sentinel"),
			kp("Extract typed errors with errors.As", 2, "errors.as", "custom error", "error type"),
			kp("Handle an error once: either log it or return it, not both", 2, "log and return", "once", "don't log", "either log"),
		},
		ModelAnswer: "Add context as errors travel up with `fmt.Errorf(\"load user %d: %w\", id, err)`, which keeps the original error in the chain. Callers test for sentinel errors like sql.ErrNoRows with errors.Is and pull out typed errors with errors.As, both of which walk the wrap chain. Handle each error once: either return it with context or log it at the boundary, not both, so logs don't repeat the same failure five times.",
		FollowUp:    "When would you define a custom error type instead of a sentinel?",
	},
	{
		ID: "err-context", Topic: "errors-context", Level: "senior",
		Prompt: "Why should context.Context be the first parameter of blocking operations, and what should you not put in it?",
		KeyPoints: []KeyPoint{
			kp("It carries cancellation and deadlines across API boundaries", 3, "cancel", "deadline", "timeout"),
			kp("Convention: ctx context.Context is the first parameter", 2, "first parameter", "first param", "first argument", "ctx context.context"),
			kp("Don't store a context in a struct", 2, "struct", "store"),
			kp("Only request-scoped values, not optional parameters or dependencies", 2, "request-scoped", "request scoped", "withvalue", "value"),
		},
		ModelAnswer: "A context carries cancellation, deadlines and request-scoped values across API boundaries, so any operation that can block (I/O, RPCs, waiting on channels) takes `ctx context.Context` as its first parameter and respects ctx.Done(). It shouldn't be stored in a struct, because its lifetime is one call or request. Values are only for request-scoped data such as trace IDs, never for optional parameters or dependencies, which should be explicit arguments.",
		FollowUp:    "What is the difference between context.WithTimeout and context.WithDeadline?",
	},
	{
		ID: "err-shutdown", Topic: "errors-context", Level: "senior",
		Prompt: "How do you implement graceful shutdown of an HTTP server in Go?",
		KeyPoints: []KeyPoint{
			kp("Listen for SIGINT/SIGTERM, for example with signal.NotifyContext", 3, "signal", "sigterm", "sigint", "notifycontext"),
			kp("Call server.Shutdown with a timeout context", 3, "shutdown", "timeout"),
			kp("Shutdown stops accepting connections and lets in-flight requests finish", 2, "in-flight", "in flight", "drain", "finish", "active connections"),
			kp("ListenAndServe returns http.ErrServerClosed, which is not a failure", 1, "errserverclosed"),
		},
		ModelAnswer: "Run ListenAndServe in a goroutine, and in main wait on signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM). When the signal arrives, create a context with a timeout and call srv.Shutdown(ctx): it stops accepting new connections and waits for in-flight requests to finish, up to the timeout. Treat http.ErrServerClosed from ListenAndServe as a normal exit. This repo's main.go follows exactly that pattern.",
		FollowUp:    "How would you also stop background workers during shutdown?",
	},
}

// Pick returns up to count questions from the given topics (all topics when
// empty), ordered by the shuffle function. It returns an error for unknown
// topics.
func Pick(topics []string, count int, shuffle func([]Question)) ([]Question, error) {
	for _, t := range topics {
		if _, ok := TopicByID(t); !ok {
			return nil, fmt.Errorf("unknown topic %q", t)
		}
	}
	var pool []Question
	for _, q := range Bank {
		if len(topics) == 0 || slices.Contains(topics, q.Topic) {
			pool = append(pool, q)
		}
	}
	if len(pool) == 0 {
		return nil, fmt.Errorf("no questions for topics %s", strings.Join(topics, ", "))
	}
	if shuffle != nil {
		shuffle(pool)
	}
	if count > 0 && count < len(pool) {
		pool = pool[:count]
	}
	return pool, nil
}
