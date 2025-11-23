run:
	go run cmd/app/main.go

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down