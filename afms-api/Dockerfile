# Image API AFMS (Go, tanpa ketergantungan luar). Build: docker build -t afms-api ./afms-api
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.20
# postgresql16-client: pg_dump untuk menu Backup; versinya harus >= server (postgres:16 di compose).
RUN adduser -D -u 10001 afms && apk add --no-cache tzdata postgresql16-client \
 && mkdir -p /data/uploads /data/backups && chown afms /data/uploads /data/backups
USER afms
# Unggahan (foto/bukti) pada dev; produksi memakai Storage lain atau volume persisten.
VOLUME ["/data/uploads"]
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
ENTRYPOINT ["api"]
