# Build stage
FROM golang:1.23-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/searup ./cmd/searup

# Runtime stage: static binary only.
FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/searup /searup
COPY config/engines.yaml /etc/searup/engines.yaml

EXPOSE 8080

USER 65534:65534
ENTRYPOINT ["/searup"]
CMD ["-config", "/etc/searup/engines.yaml"]