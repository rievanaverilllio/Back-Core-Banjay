run-api:
	HTTP_PORT=8080 go run ./app/api-user

run-consumer:
	go run ./app/consumer-user

test:
	go test ./...
