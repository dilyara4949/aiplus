FROM golang:1.24.5

WORKDIR /usr/src/app

COPY go.mod go.sum ./

RUN go mod download && go mod verify

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

COPY . .

RUN go build -v -o /usr/local/bin/app ./main.go

CMD ["app"]