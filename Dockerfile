FROM golang:1.27.3

WORKDIR /app

COPY . .

RUN go build -o main .

EXPOSE 4444

CMD ["./main"]
