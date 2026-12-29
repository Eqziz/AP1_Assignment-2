# Assignment 2 – Concurrent Web Server

A concurrent in-memory key–value HTTP server written with the Go standard library only (Go 1.22+ `http.ServeMux` method and wildcard patterns). It stores string pairs in a generic thread-safe `Store[K comparable, V any]`, counts every incoming request atomically, logs statistics every 5 seconds from a background worker goroutine, and shuts down gracefully on `SIGINT`/`SIGTERM`.

## Project structure

```text
assignment2/
├── go.mod                  # module github.com/Eqziz/assignment2 (go 1.22)
├── main.go                 # wires store, server, worker, and graceful shutdown
├── internal/
│   ├── model/model.go      # JSON request/response types
│   ├── store/              # generic Store[K comparable, V any] with sync.RWMutex
│   ├── server/             # HTTP handlers, ServeMux routes, atomic request counter
│   └── worker/             # background stats ticker goroutine with stop/done channels
├── cmd/load/main.go        # 50x20 concurrent load generator for the race experiment
├── README.md               # run instructions, sample curl session, race testing notes
├── DECISIONS.md            # race experiment table and explanations (section 4)
└── AI_USAGE.md             # AI tool usage disclosure
```

## How to run

Run the server (listens on `:8080`):

```bash
go run .
```

Run the server with the Go race detector enabled (requires a C compiler and `CGO_ENABLED=1`; on Windows, WinLibs GCC 16.2.0 is used):

```bash
go run -race .
```

Run the load generator in a second terminal while the server is running:

```bash
go run ./cmd/load
```

Run all unit tests with `-race` and static analysis:

```bash
go test -race -v ./...
go vet ./...
```

> **Windows PowerShell 5.1 note:** `curl` is an alias for `Invoke-WebRequest`, so use `curl.exe` instead and escape inner double quotes inside single-quoted JSON strings (`--data-raw '{\"key\":\"k1\",\"value\":\"v1\"}'`). On Bash/macOS/Linux, standard `curl -d '{"key":"k1","value":"v1"}'` works directly.

## Sample `curl` session

The output below was captured directly against `go run -race .` running locally on Windows PowerShell 5.1 (`Content-Type: application/json` is returned by all custom handlers; default `http.ServeMux` 405/404 responses use `text/plain; charset=utf-8`):

### 1. `POST /data` — store a pair (201 Created)

```text
> curl.exe -s -i -X POST http://localhost:8080/data -H "Content-Type: application/json" --data-raw '{\"key\":\"k1\",\"value\":\"v1\"}'
HTTP/1.1 201 Created
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:48 GMT
Content-Length: 26

{"key":"k1","value":"v1"}
```

### 2. `POST /data` — missing required field (400 Bad Request)

```text
> curl.exe -s -i -X POST http://localhost:8080/data -H "Content-Type: application/json" --data-raw '{\"key\":\"k2\"}'
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:48 GMT
Content-Length: 39

{"error":"key and value are required"}
```

### 3. `POST /data` — invalid JSON (400 Bad Request)

```text
> curl.exe -s -i -X POST http://localhost:8080/data -H "Content-Type: application/json" --data-raw '{bad'
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 30

{"error":"invalid JSON body"}
```

### 4. `GET /data` — list all pairs (200 OK)

```text
> curl.exe -s -i http://localhost:8080/data
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 12

{"k1":"v1"}
```

### 5. `GET /data/{key}` — existing key (200 OK)

```text
> curl.exe -s -i http://localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 26

{"key":"k1","value":"v1"}
```

### 6. `GET /data/{key}` — missing key (404 Not Found)

```text
> curl.exe -s -i http://localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 29

{"error":"key k9 not found"}
```

### 7. `PUT /data` — unsupported method (405 Method Not Allowed)

```text
> curl.exe -s -i -X PUT http://localhost:8080/data
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 19

Method Not Allowed
```

### 8. `GET /unknown` — unknown path (404 Not Found)

```text
> curl.exe -s -i http://localhost:8080/unknown
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 19

404 page not found
```

### 9. `DELETE /data/{key}` — existing key (200 OK)

```text
> curl.exe -s -i -X DELETE http://localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 17

{"deleted":"k1"}
```

### 10. `DELETE /data/{key}` — already deleted key (404 Not Found)

```text
> curl.exe -s -i -X DELETE http://localhost:8080/data/k1
HTTP/1.1 404 Not Found
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 29

{"error":"key k1 not found"}
```

### 11. `GET /stats` — request count, key count, and uptime (200 OK)

All 10 prior requests (including the 400, 404, and 405 responses) plus this `/stats` request itself are counted:

```text
> curl.exe -s -i http://localhost:8080/stats
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 29 Dec 2026 11:47:49 GMT
Content-Length: 44

{"requests":11,"keys":0,"uptime_seconds":0}
```

## Race Detector Testing (C4)

The server was tested with `go run -race .` under two concurrent workloads:

1. **Parallel `curl.exe` requests:** Immediately after the 11-request session above, 8 concurrent PowerShell background jobs each ran 5 cycles of `POST /data`, `GET /data/{key}`, and `GET /stats` (8 × 5 × 3 = 120 concurrent requests). After waiting 5 seconds for the background worker tick and calling `GET /stats` once more:
   - Final `/stats` response: `{"requests":132,"keys":40,"uptime_seconds":8}` (11 + 120 + 1 = 132)
   - Worker log: `2026/12/29 16:47:53 [worker] stats: requests=131 keys=40`
   - Race detector output: **none** (0 `WARNING: DATA RACE` reports)
2. **Load generator (`cmd/load`):** Against a fresh `go run -race .` server, `go run ./cmd/load` launched 50 goroutines × 20 `POST /data` requests (1000 POSTs) followed by 1 `GET /stats`:
   - `POST requests sent: 1000 (succeeded: 1000, failed: 0)`
   - `Total requests sent (including GET /stats): 1001`
   - `Server /stats reports: requests=1001, keys=1000, uptime_seconds=1`
   - Race detector output: **none** (0 `WARNING: DATA RACE` reports)
