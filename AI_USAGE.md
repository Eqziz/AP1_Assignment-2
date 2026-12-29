# AI Usage Disclosure

I used **Antigravity** (AI coding assistant) during this assignment for the following tasks:

- Planning the implementation steps and package layout to match the assignment specification.
- Scaffolding and implementing the Go packages (`internal/model`, `internal/store`, `internal/server`, `internal/worker`, `main.go`, `cmd/load/main.go`) and unit tests.
- Diagnosing the missing C compiler on Windows (`CGO_ENABLED=0`) and installing WinLibs GCC so `go run -race .` and `go test -race ./...` could run locally.
- Running the live `curl.exe` session, the 3-run race experiment, the mid-load graceful shutdown check, and the post-checkpoint `Store.Len()` optimization.
- Reviewing and drafting documentation (`README.md`, `DECISIONS.md`, and this file) based strictly on observed local command outputs.

All code, tests, race-detector experiments, and shutdown checks were executed and verified locally in this repository. I have reviewed the implementation to ensure I can explain every type, lock, channel, goroutine, and shutdown step during the Defence Quiz.
