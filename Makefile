.PHONY: build test lint fmt vet clean

build:
	go build -o tg-archiver .

test:
	go test ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

clean:
	rm -f tg-archiver
	rm -rf output/
