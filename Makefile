# Tandang — pintasan. Semua bisa juga dijalankan langsung dengan `go run main.go` / `go build`.
.PHONY: run build test
run:          ## dev: build React bila berubah, lalu jalan di :8080
	go run main.go
build:        ## satu binary ./undangan-niskala (React di-embed)
	go run main.go -build-only && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o undangan-niskala main.go
test:
	go vet ./... && go test ./...
