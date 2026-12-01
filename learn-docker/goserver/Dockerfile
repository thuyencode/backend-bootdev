FROM golang:alpine AS builder
COPY go.mod main.go /src/
RUN cd /src && go build -o goserver .

FROM debian:stable-slim
COPY --from=builder /src/goserver /bin/goserver
ENV PORT=8991
CMD ["/bin/goserver"]
