# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/server . \
 && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/kicker ./cmd/cli \
 && mkdir -p /out/data \
 && chown 65532:65532 /out/data

FROM scratch

COPY --from=builder /out/server /server
COPY --from=builder /out/kicker /kicker
COPY --from=builder --chown=65532:65532 /out/data /data

USER 65532:65532

EXPOSE 8976
VOLUME ["/data"]

ENTRYPOINT ["/server"]
CMD ["--path", "/data/goKicker.db"]
