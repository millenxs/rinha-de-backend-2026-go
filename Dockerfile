FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/api /app/api
COPY resources/mcc_risk.json /app/resources/mcc_risk.json
COPY resources/normalization.json /app/resources/normalization.json
COPY resources/example-references.json /app/resources/example-references.json
ENV RESOURCE_DIR=/app/resources
ENV ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/app/api"]
