# ---------- Build Stage ----------
FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# ---------- Runtime Stage ----------
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8000

CMD ["./server"]


# Iska fayda
# Final image bahut chhoti hogi.
# Build tools runtime image me nahi jayenge.
# Production me isi approach ka use hota hai.