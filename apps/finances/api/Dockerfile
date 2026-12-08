FROM golang:1.27

WORKDIR /usr/src/app

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ .
RUN go build -v -o /usr/local/bin/app ./...

CMD ["app"]