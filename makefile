build:
	@ go build -o ./bin/app ./cmd/medvet-backend/main.go & cp .env ./bin

run:
	@ go run ./cmd/medvet-backend

lambda: 
	@  GOOS=linux CGO_ENABLED=0 GOARCH=arm64 go build -tags lambda.norpc -o bootstrap ./cmd/medvet-backend/main.go
	@  zip go_lambda.zip bootstrap 

test:
	@ go test -v ./tests