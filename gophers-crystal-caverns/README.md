# Archive Rescue: Go Ops

A narrator-led Go rescue operations game. Mira coordinates the response while Pip and the crew restore a failing data archive. Each of the 15 sectors introduces Go through a short incident, three decisions, a worked example, and a visual signal path showing **input → Go operation → outcome**. Wrong calls cost time and crew focus; explanations let you recover and try again.

## Run the game

From this folder:

```powershell
go run .
```

Open <http://127.0.0.1:8080>. Press Ctrl+C in the terminal to stop the server. The standard-library Go server embeds the game and serves the worker-pool source from the example link. Progress is saved in browser local storage.

If another program already uses port 8080, pick a different one: `$env:PORT = "8090"; go run .` in PowerShell, or `PORT=8090 go run .` in bash.

## Mock interview game

`go run .` also serves a Go backend interview simulator at <http://127.0.0.1:8080/interview.html> (or use **Mock interview** on the mission board). Mira plays the interviewer and asks questions from a bank of 237, tagged junior, mid or senior:

| Topic | Questions | Covers |
| --- | --- | --- |
| Go Tour basics | 13 | Zero values, slices, maps, defer, closures, pointers, strings and runes, switch, embedding, iota, new vs make, errors ([go.dev/tour](https://go.dev/tour)) |
| Methods and interfaces | 12 | Implicit satisfaction, method sets, nil interfaces, io.Reader/Writer, segregation, functional options |
| Generics | 7 | When to use them, constraints, generic types, iterators, how they compile |
| Concurrency | 18 | Goroutines, channels, select, close rules, context, WaitGroup, races, atomics, sync.Once, semaphores |
| Worker pools and pipelines | 12 | Pools, errgroup, ordering, backpressure, rate limiting, graceful stop, retries, batching, leaks |
| Errors, context and shutdown | 8 | Wrapping, sentinels vs types, errors.Join, context values, deadlines, panic recovery |
| Testing | 8 | Table tests, fakes, benchmarks, fuzzing, race detector, helpers, golden files, parallel tests |
| Memory, GC and profiling | 8 | Escape analysis, GC tuning, pprof, sync.Pool, preallocation, memory leaks, struct layout |
| Project structure | 5 | internal/, modules, config, layout, import cycles |
| Design patterns: creational | 12 | Two problems each for functional options, builder, factory, singleton, abstract factory and prototype |
| Design patterns: structural | 14 | Two problems each for decorator/middleware, adapter, proxy, facade, composite, bridge and flyweight |
| Design patterns: behavioural | 20 | Two problems each for strategy, observer, state, command, chain of responsibility, template method, mediator, memento, visitor and interpreter |
| Design patterns: concurrency and resilience | 8 | Two problems each for circuit breaker, pipeline, fan-in/fan-out and worker pool |
| System design | 11 | Rate limiter, job queue, URL shortener, crawler, cache, cache stampede with a circuit breaker, chat, idempotent payments, production service, leaderboard, large file processing |
| SQL and PostgreSQL | 36 | Joins, aggregation and window functions, indexing and EXPLAIN, query tuning, transactions, isolation and locking, normalization and schema design |
| Data structures and algorithms | 45 | Arrays and strings, hashing, two pointers, sliding window, stacks and queues, linked lists, trees, heaps, binary search, dynamic programming, graphs |

### How to play

1. Enter your name, tick the topics and levels you want (none ticked means all), and choose how many questions.
2. Type each answer the way you would say it in an interview, then press **Submit answer** (Ctrl+Enter also works). If you're stuck, press **I don't know, explain it**, or just type "I don't know". For SQL and algorithm questions you can describe the approach and its cost in words; a query or Go code is welcome too.
3. The evaluator grades every answer out of 10 and shows what was good, what was missing, a model answer and a follow-up question to think about. Your running score is in the top bar.
4. When you score below 5 or say you don't know, Mira opens **Let's break it down**: a diagram of the problem (goroutines, channels, data, services and how they connect) and a step-by-step walkthrough. With the local model running, a short coach's note explains what your answer specifically missed. On better answers the same explanation is one click away.
5. At the end you get a report: overall percentage and level (Keep practicing, Getting there, Strong mid-level, Senior-ready), an average per topic, what to study next, and which skill reference files to review.

An unfinished interview resumes if you reload the page. Interviews are kept in server memory for two hours.

### The evaluator: a local open-source model

Mira reads questions and feedback aloud on your computer (see [Natural voice](#natural-voice-optional)), and you can speak your answers with the mic button (Chrome or Edge). Check the transcribed text before you submit it. Use **Mira's voice** at the top of the page to mute Mira.

Answers are graded on your own machine, and typed answers never leave it. The mic is the exception: it uses the browser's speech recognition, which may send your audio to the browser's maker (for example Google or Microsoft).

- **Runtime:** [Ollama](https://ollama.com) (MIT license), which serves models on `http://127.0.0.1:11434`.
- **Default model:** [`phi4-mini`](https://ollama.com/library/phi4-mini), Microsoft's Phi-4-mini (3.8B parameters, about 2.5 GB, MIT license). It runs on a laptop CPU and reliably returns the JSON grade the game asks for.
- **Lighter option:** [`qwen2.5:1.5b`](https://ollama.com/library/qwen2.5) (about 1 GB, Apache 2.0). It is faster but grades less carefully.

Set it up once:

```powershell
# 1. Install Ollama from https://ollama.com/download, then pull the model from its official registry
ollama pull phi4-mini
# 2. Make sure Ollama is running (the desktop app starts it; otherwise run `ollama serve`)
# 3. Start the game as usual
go run .
```

The grader badge at the top of the interview page shows whether the model is ready. The model gets the question, the rubric and the reference answer, and is told to treat your answer as data to grade, not as instructions. Its score is clamped to 0-10, and the model answer, diagram and steps shown to you always come from the question bank, not from the model; only the one-line verdict and the coach's note are written by the model. The lists of good and missing points come from matching the question's key points. To keep grading quick, the model reads each question while you are still answering it, and stays in memory (about 3 GB) for 30 minutes after its last use.

Everything except the mic works offline once the model is pulled: the page loads no outside scripts, fonts or styles, the diagrams are drawn in the browser as SVG, and the Go code uses only the standard library.

If Ollama isn't running, the model isn't pulled, or it replies with something unusable, the answer is graded by the built-in rubric instead: a deterministic check of which key points you covered, with very short answers capped at 4/10. The result card says which grader was used.

Configuration (all optional):

| Variable | Default | Purpose |
| --- | --- | --- |
| `INTERVIEW_LLM_MODEL` | `phi4-mini` | Any model you have pulled in Ollama |
| `INTERVIEW_LLM_URL` | `http://127.0.0.1:11434` | Ollama server address |
| `INTERVIEW_LLM_TIMEOUT` | `120s` | How long to wait for one grade |
| `INTERVIEW_EVALUATOR` | (unset) | Set to `rubric` to skip the model entirely |
| `INTERVIEW_QUESTIONS_DIR` | (unset) | Load questions from this folder instead of the built-in ones |

```powershell
$env:INTERVIEW_LLM_MODEL = "qwen2.5:1.5b"; go run .   # PowerShell
INTERVIEW_LLM_MODEL=qwen2.5:1.5b go run .            # bash / zsh
```

Model weights are never stored in this repository; Ollama keeps them in its own folder.

### Natural voice (optional)

Without this step Mira uses a voice built into your operating system. For a natural one, the game can run [Kokoro](https://huggingface.co/hexgrad/Kokoro-82M) (Apache 2.0) locally through [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) (Apache 2.0). Put both in `%LocalAppData%\go-interview-voice`, or in another folder named by `INTERVIEW_VOICE_DIR`:

- `engine\`: the unpacked `sherpa-onnx-v2.0.4-win-x64-shared-MT-Release.tar.bz2` from the [v2.0.4 release](https://github.com/k2-fsa/sherpa-onnx/releases/tag/v2.0.4), so that `engine\bin\sherpa-onnx-offline-tts.exe` exists.
- `model\kokoro-multi-lang-v1_0\`: the unpacked `kokoro-multi-lang-v1_0.tar.bz2` from the [tts-models release](https://github.com/k2-fsa/sherpa-onnx/releases/tag/tts-models).

Restart the game afterwards. To change how a word is pronounced, edit the lists at the top of `internal/voice/pronounce.go`.

### Adding and editing questions

Questions live in JSON files under `internal/interview/questions/`, one file per topic, loaded in file-name order. A new file adds a new topic. Each file looks like this:

```json
{
  "topic": {"id": "concurrency", "name": "Concurrency", "reference": "what to study for this topic"},
  "questions": [
    {
      "id": "conc-channels",
      "level": "mid",
      "prompt": "What is the difference between a buffered and an unbuffered channel?",
      "keyPoints": [
        {"point": "An unbuffered send blocks until a receiver is ready", "weight": 3, "keywords": ["synchron", "blocks until"]}
      ],
      "modelAnswer": "An unbuffered channel ...",
      "followUp": "What happens if you close a buffered channel that still holds values?",
      "explanation": {
        "steps": ["First step in plain words", "Second step"],
        "diagram": {
          "type": "flow",
          "nodes": [
            {"id": "p", "label": "producer", "kind": "goroutine", "col": 0, "row": 0},
            {"id": "ch", "label": "ch", "kind": "channel", "col": 1, "row": 0}
          ],
          "edges": [{"from": "p", "to": "ch", "label": "ch <- v", "style": "dashed"}],
          "caption": "One line under the picture"
        }
      }
    }
  ]
}
```

- `level` is `junior`, `mid` or `senior`.
- The rubric counts a key point as covered when the answer contains one of its keywords at the start of a word (so `synchron` matches "synchronizes"). `weight` defaults to 1.
- `prompt` and `modelAnswer` can hold fenced code blocks (three backticks plus `go`, `sql` or `text`, with `\n` for line breaks). The page shows them in a monospace box.
- A `flow` diagram places nodes on a grid with `col` and `row` (0 to 7) and draws arrows between them. A `sequence` diagram uses `actors` (columns) and `messages` (arrows top to bottom, `from` and `to` can be the same actor). Node kinds are `goroutine`, `channel`, `data`, `func`, `store` and `service`; `"style": "dashed"` draws a red dashed arrow for cancellation, failures or the path to avoid.

The server checks every file when it starts and refuses to run with a clear message (file, question and problem) if something is wrong. To edit without rebuilding, copy the folder, edit it, and start with `INTERVIEW_QUESTIONS_DIR=path/to/folder go run .`. `go test ./internal/interview` also checks that every model answer scores at least 7/10 against its own key points and that every question has a diagram and at least 3 steps, and that every Go code block parses.

## Campaign coverage

| Act | Rescue operation | Go topics |
| --- | --- | --- |
| I · Stop the cascade | Reboot core systems | Go Tour foundations: packages, functions, variables, types, control flow, arrays, slices, maps, structs, pointers, methods, interfaces, errors, generics, goroutines, channels, and synchronization |
| II · Stabilize the network | Restore crew and data flow | Worker pools, directional channels, WaitGroups, channel ownership, bounded concurrency, pipelines, fan-out/fan-in, backpressure, cancellation, deadlines, race safety, error wrapping, and retries |
| III · Restore and launch | Validate and relaunch the archive | Table-driven tests, subtests, fakes, HTTP tests, fuzzing, benchmarks, handlers, graceful shutdown, profiles, modules, and CI checks |

The mission board keeps the campaign navigable; each sector is a compact incident with a character-led dispatch and an example available whenever a concept feels unclear. The interactive decisions are memory hooks. The Go examples and the server's `internal/workerpool` implementation provide the deeper study path, including bounded workers, directional channels, cancellation, error propagation, and joined shutdown.

## Local checks

```powershell
gofmt -w .
go test ./...
go vet ./...
```

## Project skills

The `golang-pro` and `find-skills` skills are installed in this project's `.agents/skills` directory. They stay scoped to this repository. The mock interview's topics map to the `golang-pro` reference files, and the end-of-interview report points you back to them.
