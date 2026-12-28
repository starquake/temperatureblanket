# The client is built first and embedded in the Go binary: one process, one file.
FROM docker.io/library/node:26-alpine AS client
WORKDIR /src/client
COPY client/package.json client/package-lock.json ./
RUN npm ci
COPY client ./
RUN npm run build

FROM docker.io/library/golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY --from=client /src/internal/web/dist internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -o /blanket ./cmd/blanket && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /blanket /blanket
COPY --from=build --chown=65532:65532 /data /data
ENV BLANKET_DATA_DIR=/data
EXPOSE 8080
ENTRYPOINT ["/blanket"]
