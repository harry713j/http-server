run: build
	./bin/http-server

build:
	go build -o ./bin/http-server .

test:
	go test -v ./...