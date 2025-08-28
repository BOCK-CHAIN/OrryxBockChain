FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY . .
RUN go mod download
RUN go build -o /bin/node ./cmd/node


FROM alpine:3.18
WORKDIR /app
COPY --from=builder /bin/node /usr/local/bin/nod
COPY configs/ /app/configs/

ENTRYPOINT ["node"]