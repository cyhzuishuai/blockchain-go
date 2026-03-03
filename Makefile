build:
	go build -o ./bin/blockchain 

test:
	go test -v ./...

run: build
	./bin/blockchain