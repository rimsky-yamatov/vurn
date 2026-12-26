.PHONY: build test race bench dist clean

build:
	go build -o vurn .

test:
	gofmt -l .
	go vet ./...
	go test ./...

race:
	go test -race ./...

bench:
	go test -run XXX -bench . -benchmem

dist:
	GOOS=linux GOARCH=amd64 go build -o dist/vurn-linux-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o dist/vurn-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build -o dist/vurn-windows-amd64.exe .

clean:
	rm -rf vurn dist
