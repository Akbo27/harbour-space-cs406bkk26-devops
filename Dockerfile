FROM golang:1.27.3 AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /main .

FROM scratch

COPY --from=builder /main /main

EXPOSE 4444

HEALTHCHECK --interval=10s --timeout=2s --retries=3 CMD ["/main", "healthcheck"]

CMD ["/main"]
