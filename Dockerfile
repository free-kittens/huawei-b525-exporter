FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS builder
WORKDIR /src

ARG TARGETOS
ARG TARGETARCH

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /out/huawei-b525-exporter ./

FROM gcr.io/distroless/static-debian12
COPY --from=builder /out/huawei-b525-exporter /huawei-b525-exporter

EXPOSE 9101
ENTRYPOINT ["/huawei-b525-exporter"]
