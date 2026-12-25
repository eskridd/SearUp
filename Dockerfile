# Build stage
FROM golang:1.23-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/searup ./cmd/searup

# Runtime stage: static binary only.
FROM alpine:3.20

RUN apk add --no-cache ca-certificates && adduser -D -u 65534 nonroot
COPY --from=build /out/searup /searup
COPY config/engines.yaml /etc/searup/engines.yaml

EXPOSE 8080

USER 65534:65534
ENTRYPOINT ["/searup"]
CMD ["-config", "/etc/searup/engines.yaml"]