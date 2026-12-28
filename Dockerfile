# syntax=docker/dockerfile:1.29

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH=arm64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /logvalet ./cmd/logvalet/

FROM gcr.io/distroless/base-debian12:nonroot
COPY --from=builder /logvalet /logvalet
USER nonroot:nonroot
ENTRYPOINT ["/logvalet"]
CMD ["--help"]
