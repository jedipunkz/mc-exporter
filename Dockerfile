FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o mc-exporter .

FROM scratch
COPY --from=builder /app/mc-exporter /mc-exporter
EXPOSE 9155
ENTRYPOINT ["/mc-exporter"]
