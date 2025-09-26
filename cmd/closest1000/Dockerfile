FROM golang:1.22 AS build
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/closest1000 ./cmd/closest1000

FROM gcr.io/distroless/static-debian12
WORKDIR /data
COPY --from=build /bin/closest1000 /closest1000
ENTRYPOINT ["/closest1000"]
