FROM golang:1.22.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/payments ./cmd/payments
COPY internal/events ./internal/events
COPY internal/messaging ./internal/messaging
COPY internal/payments ./internal/payments
RUN CGO_ENABLED=0 go build -o /payments ./cmd/payments

FROM scratch
COPY --from=build /payments /payments
EXPOSE 8081
ENTRYPOINT ["/payments"]
