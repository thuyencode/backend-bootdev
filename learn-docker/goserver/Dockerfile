FROM golang:alpine AS builder

WORKDIR /build

COPY . .
RUN GOOS=linux CGO_ENABLED=0 go build

FROM gcr.io/distroless/static-debian13 AS final

COPY --from=builder /build/goserver /bin/goserver

ENV PORT=8991

CMD ["/bin/goserver"]
