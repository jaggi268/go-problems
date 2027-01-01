# Archive Rescue: Go Ops

A narrator-led Go rescue operations game. Mira coordinates the response while Pip and the crew restore a failing data archive. Each of the 15 sectors introduces Go through a short incident, three decisions, a worked example, and a visual signal path showing **input → Go operation → outcome**. Wrong calls cost time and crew focus; explanations let you recover and try again.

## Run the game

From this folder:

```powershell
go run .
```

Open <http://127.0.0.1:8080>. Press Ctrl+C in the terminal to stop the server. The standard-library Go server embeds the game and serves the worker-pool source from the example link. Progress is saved in browser local storage.

## Mock interview game

`go run .` also serves a Go interview simulator at <http://127.0.0.1:8080/interview.html> (or use **Mock interview** on the mission board). Mira plays the interviewer and asks senior-level questions drawn from the `golang-pro` skill in `.agents/skills`: concurrency, interfaces, generics, testing, project structure, and errors, context and shutdown.

### How to play

1. Enter your name, tick the topics you want (none ticked means all), and choose how many questions.
2. Type each answer the way you would say it in an interview, then press **Submit answer** (Ctrl+Enter also works). **Skip question** scores 0 and shows the model answer.
3. The evaluator grades every answer out of 10 and shows what was good, what was missing, a model answer and a follow-up question to think about. Your running score is in the top bar.
4. At the end you get a report: overall percentage and level (Keep practicing, Getting there, Strong mid-level, Senior-ready), an average per topic, what to study next, and which skill reference files to review.

An unfinished interview resumes if you reload the page. Interviews are kept in server memory for two hours.

### The evaluator: a local open-source model

Answers are graded on your own machine. Nothing is sent to the internet.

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

The grader badge at the top of the interview page shows whether the model is ready. The model gets the question, the rubric and the reference answer, and is told to treat your answer as data to grade, not as instructions. Its score is clamped to 0-10, and the model answer shown to you always comes from the question bank, not from the model.

If Ollama isn't running, the model isn't pulled, or it replies with something unusable, the answer is graded by the built-in rubric instead: a deterministic check of which key points you covered, with very short answers capped at 4/10. The result card says which grader was used.

Configuration (all optional):

| Variable | Default | Purpose |
| --- | --- | --- |
| `INTERVIEW_LLM_MODEL` | `phi4-mini` | Any model you have pulled in Ollama |
| `INTERVIEW_LLM_URL` | `http://127.0.0.1:11434` | Ollama server address |
| `INTERVIEW_LLM_TIMEOUT` | `120s` | How long to wait for one grade |
| `INTERVIEW_EVALUATOR` | (unset) | Set to `rubric` to skip the model entirely |

```powershell
$env:INTERVIEW_LLM_MODEL = "qwen2.5:1.5b"; go run .   # PowerShell
INTERVIEW_LLM_MODEL=qwen2.5:1.5b go run .            # bash / zsh
```

Model weights are never stored in this repository; Ollama keeps them in its own folder.

### Adding questions

Questions live in `internal/interview/questions.go`. Each one has a prompt, key points with keywords and weights for the rubric, a model answer and a follow-up. `go test ./internal/interview` checks that every model answer scores at least 7/10 against its own rubric.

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
