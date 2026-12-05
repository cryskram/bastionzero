FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/opsbeacon ./cmd/server && mkdir -p /out/data


FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/opsbeacon /opsbeacon
COPY --from=build --chown=65532:65532 /out/data /data
COPY configs/monitors.yaml /etc/opsbeacon/monitors.yaml
ENV OPSBEACON_LISTEN_ADDR=:8080 \
    OPSBEACON_CONFIG_FILE=/etc/opsbeacon/monitors.yaml \
    OPSBEACON_DB_PATH=/data/opsbeacon.db
EXPOSE 8080
ENTRYPOINT ["/opsbeacon"]
