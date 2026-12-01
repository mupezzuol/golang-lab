# golang-lab

A minimal Go project layout using only the standard library.

## Structure

```
golang-lab/
├── cmd/app/main.go          # entry point (package main)
├── internal/
│   ├── calculator/          # Sum, Subtract, Multiply, Divide + a Calculator struct
│   │   ├── calculator.go
│   │   └── calculator_test.go
│   └── loops/               # every shape of Go's `for` loop
│       ├── loops.go
│       └── loops_test.go
├── go.mod
└── Makefile
```

## Commands

| Command      | What it does                         |
|--------------|--------------------------------------|
| `make run`   | `go run ./cmd/app`                   |
| `make test`  | `go test -v -race ./...`             |
| `make cover` | `go test -cover ./...`               |
| `make bench` | `go test -bench=. -benchmem ./...`   |
| `make vet`   | `go vet ./...`                       |
| `make fmt`   | `gofmt -s -w .`                      |

Run a single test: `go test -run TestSum ./internal/calculator`
