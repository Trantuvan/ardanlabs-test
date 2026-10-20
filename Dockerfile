# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-alpine AS dev

WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY . .

CMD ["air"]

FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /app
RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x

COPY . .

RUN go build -o ./server ./main.go

FROM alpine:3.24

WORKDIR /app
EXPOSE 80
COPY --from=build /app/server /app/
COPY static/ static/
CMD [ "./server" ]