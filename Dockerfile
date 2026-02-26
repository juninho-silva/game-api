FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o game-api ./cmd/api

FROM alpine
COPY --from=build /app/game-api /game-api
EXPOSE 8080
CMD ["/game-api"]