# Stage 1: Build static CGO_ENABLED=0 plugin binary
FROM docker.io/library/golang:1.27-alpine AS builder
WORKDIR /src

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/longmorse-text ./cmd/longmorse-text

# Stage 2: Minimal scratch runtime running directly as non-root 65532:65532
FROM scratch

COPY --from=builder /out/longmorse-text /usr/local/bin/longmorse-text

ENV LONGMORSE_TEXT_LISTEN_ADDR=":8081"
USER 65532:65532
EXPOSE 8081

ENTRYPOINT ["/usr/local/bin/longmorse-text"]
