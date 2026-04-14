FROM golang:1.25

LABEL maintainer="din@epost.no"
LABEL stage=builder

# Main
WORKDIR /go/src/app/cmd/server

# Resources
COPY ./cmd /go/src/app/cmd
COPY ./internal /go/src/app/internal
COPY ./go.mod /go/src/app/go.mod
COPY ./go.sum /go/src/app/go.sum

# Compile binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o server

# Port
EXPOSE 8080

# Instantiate binary
CMD ["./server"]