FROM golang:1.22-alpine AS compilador

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build -o minigit ./cmd/minigit

FROM alpine:3.19

WORKDIR /app

COPY --from=compilador /app/minigit /usr/local/bin/minigit

RUN chmod +x /usr/local/bin/minigit

ENTRYPOINT ["minigit"]
