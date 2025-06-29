# syntax=docker/dockerfile:1

FROM golang:1.23 AS test
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Run tests
CMD ["go", "test", "./..."]

FROM golang:1.23 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/keplor-core ./cmd/server

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/keplor-core /bin/keplor-core
USER nonroot
EXPOSE 2413
