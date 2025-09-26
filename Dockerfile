FROM golang:1.23.5-alpine AS builder

LABEL authors="aleksandrnikitin-and-veniaminshemiakin"

WORKDIR /app

COPY . .

RUN go build -o exp ./cmd

FROM alpine:latest

COPY --from=builder /app/exp /exp
COPY input.fasta /input.fasta
COPY input.txt /input.txt

CMD ["/exp"]