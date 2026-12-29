FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server

FROM alpine:3.23
WORKDIR /app/server
RUN apk add --no-cache ca-certificates \
    && mkdir -p data/files \
    && chown 65532:65532 data/files \
    && chmod 0700 data/files
COPY --from=build /server ./server
USER 65532:65532
ENTRYPOINT ["./server"]
