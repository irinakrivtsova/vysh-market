FROM golang:1.22.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/orders ./cmd/orders
COPY internal/events ./internal/events
COPY internal/messaging ./internal/messaging
COPY internal/orders ./internal/orders
RUN CGO_ENABLED=0 go build -o /orders ./cmd/orders

FROM scratch
COPY --from=build /orders /orders
EXPOSE 8082
ENTRYPOINT ["/orders"]
