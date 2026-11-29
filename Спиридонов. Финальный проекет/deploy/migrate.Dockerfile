FROM golang:1.23-alpine
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.24.1
WORKDIR /app
COPY ledger/migrations ./migrations
ENTRYPOINT ["goose", "-dir", "/app/migrations"]
CMD ["up"]
