FROM golang:1-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vaultbin . \
 && mkdir /out/data

FROM alpine:3
RUN adduser -D -H -u 10001 vaultbin
COPY --from=build /out/vaultbin /usr/local/bin/vaultbin
# Owned by the app user so a fresh named volume on /data is writable.
COPY --from=build --chown=vaultbin:vaultbin /out/data /data
USER vaultbin
WORKDIR /data
ENV VAULTBIN__HOST=0.0.0.0 \
    VAULTBIN__PORT=8080 \
    VAULTBIN__DATABASE__PATH=/data/vaultbin.db
EXPOSE 8080
CMD ["vaultbin"]
