APP_NAME=hello-go

.PHONY: run build test fmt tidy cross clean

run:
	go run main.go

build:
	go build -o $(APP_NAME)

test:
	go test -v ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

cross:
	GOOS=linux GOARCH=amd64 go build -o $(APP_NAME)-linux-amd64
	GOOS=darwin GOARCH=arm64 go build -o $(APP_NAME)-darwin-arm64
	GOOS=windows GOARCH=amd64 go build -o $(APP_NAME)-windows-amd64.exe

clean:
	rm -f hello-go hello-go-*
