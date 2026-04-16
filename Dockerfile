# --- STAGE 1: Byggesteg (Builder) ---
FROM golang:1.25 AS builder

LABEL maintainer="sonnikn@stud.ntnu.no"
LABEL stage=builder

# Setter arbeidsmappen i containeren
WORKDIR /app

# Kopierer go.mod og go.sum først for å utnytte Docker caching
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Kompilerer Go-koden til en binærfil.
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o server ./cmd/server/main.go

# --- STAGE 2: Kjøresteg (Runtime) ---
FROM alpine:latest

LABEL maintainer="sonnikn@stud.ntnu.no"

# Installerer sertifikater (Kreves for Firebase, Open-Meteo, OpenAQ etc.)
RUN apk --no-cache add ca-certificates

# Setter rotmappen som arbeidsmappe
WORKDIR /

# Kopierer KUN den ferdigkompilerte filen fra "builder"-steget over til dette steget
COPY --from=builder /app/server .

# Dokumenterer hvilken port appen lytter på
EXPOSE 8080

# Starter serveren
CMD ["./server"]