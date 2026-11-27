ifneq (,$(wildcard .env))
    include .env
    export
endif

build:
	GOOS=linux GOARCH=amd64 go build
image:
	docker build . -t thuyencode/goserver:$(VERSION) -t thuyencode/goserver:latest
push-image: image
	docker push thuyencode/goserver:$(VERSION)
	docker push thuyencode/goserver:latest
run:
	godotenv -f .env go run .
clean:
	go clean
