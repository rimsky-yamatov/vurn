.PHONY: build test dist clean

build:
	go build -o vurn .

test:
	gofmt -l .
	go vet ./...
	go test ./...

dist:
	GOOS=linux GOARCH=amd64 go build -o dist/vurn-linux-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o dist/vurn-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build -o dist/vurn-windows-amd64.exe .

clean:
	rm -rf vurn dist
