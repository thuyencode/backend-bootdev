dev:
	air
run:
	go run .
test:
	go test -json ./... | gotestfmt
fmt:
	golangci-lint fmt
lint:
	golangci-lint run
fix:
	golangci-lint run --fix
clean:
	go clean

db-migrate-up:
	godotenv -f .env goose up

db-migrate-down:
	godotenv -f .env goose down

db-migrate-status:
	godotenv -f .env goose status

sqlc:
	sqlc generate
