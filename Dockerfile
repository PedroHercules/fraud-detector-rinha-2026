FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.22

WORKDIR /app

COPY --from=build /out/api ./api
COPY resources/normalization.json ./resources/
COPY resources/mcc_risk.json ./resources/
COPY resources/vectors.u16 ./resources/
COPY resources/labels.bin ./resources/

EXPOSE 8080

ENTRYPOINT ["./api"]
