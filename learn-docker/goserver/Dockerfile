FROM golang:alpine AS builder
COPY go.mod main.go /src/
RUN cd /src && CGO_ENABLED=0 go build -o goserver .

FROM scratch
COPY --from=builder /src/goserver /bin/goserver
ENV PORT=8991
CMD ["/bin/goserver"]
