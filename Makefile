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
	@python3 -c 'import re, sys; \
		cf = open("Containerfile").read(); \
		go_cf = re.search(r"FROM\s+\S*golang:(\d+\.\d+)", cf); \
		assert go_cf, "Missing golang FROM line in Containerfile"; \
		expected = go_cf.group(1); \
		errs = []; \
		[errs.append(f"{f}: go-version={v} != Containerfile {expected}") \
		 for f in (".github/workflows/ci.yml", ".github/workflows/release.yml") \
		 for v in re.findall(r"go-version:\s*\"?(\d+\.\d+)\"?", open(f).read()) if v != expected]; \
		errs and (print("\n".join(errs), file=sys.stderr), sys.exit(1)); \
		print("Toolchain versions aligned: go=%s" % expected)'
