FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/assets-tracker ./cmd/assets-tracker

FROM alpine:3.22
RUN apk add --no-cache ca-certificates su-exec tzdata
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=build /out/assets-tracker /app/assets-tracker
COPY --chmod=0755 deploy/docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
ENV DB_PATH=/data/assets-tracker.db
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["/app/assets-tracker"]
