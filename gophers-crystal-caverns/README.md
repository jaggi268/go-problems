# Archive Rescue: Go Ops

A narrator-led Go rescue operations game. Mira coordinates the response while Pip and the crew restore a failing data archive. Each of the 15 sectors introduces Go through a short incident, three decisions, a worked example, and a visual signal path showing **input → Go operation → outcome**. Wrong calls cost time and crew focus; explanations let you recover and try again.

## Run the game

From this folder:

```powershell
go run .
```

Open <http://127.0.0.1:8080>. Press Ctrl+C in the terminal to stop the server. The standard-library Go server embeds the game and serves the worker-pool source from the example link. Progress is saved in browser local storage.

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

The `golang-pro` and `find-skills` skills are installed in this project's `.agents/skills` directory. They stay scoped to this repository.
