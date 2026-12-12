.PHONY: build test lint container clean hygiene

lint:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	go vet ./...
	golangci-lint run ./...

test:
	go test -count=1 -cover ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o longmorse-text ./cmd/longmorse-text

container:
	podman build -t localhost/longmorse-text:local -f Containerfile .

clean:
	rm -f longmorse-text

hygiene:
	@bad=$$(git ls-files | xargs -r grep -nE '([/]home/[A-Za-z0-9._-]+|[/]Users/[A-Za-z0-9._-]+|C:\\Users\\[A-Za-z0-9._-]+)' || true); \
	if [ -n "$$bad" ]; then \
		echo "Disallowed local filesystem paths in tracked files:"; \
		echo "$$bad"; \
		exit 1; \
	fi
