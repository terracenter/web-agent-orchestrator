.PHONY: dev test pruebas-docker security build lint clean

dev:
	go run ./cmd/oawd

test:
	go test ./...
	go test -race ./...
	go vet ./...

# Pruebas con base de datos en Docker (se corren en la miniPc, reusando su PostgreSQL).
pruebas-docker:
	docker compose -f compose.test.yml run --rm tests

security:
	govulncheck ./...
	gosec ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/oawd ./cmd/oawd

lint:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
	go vet ./...

clean:
	rm -rf bin
