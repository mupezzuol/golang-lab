.PHONY: run test cover bench vet fmt

run:
	go run ./cmd/app

test:
	go test -v -race ./...

cover:
	go test -cover ./...

bench:
	go test -bench=. -benchmem ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .
