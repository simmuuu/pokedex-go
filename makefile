.PHONY: build test run clean

build:
	@go build .

test:
	@go test -v ./...

run: build
	@./pokedex-go

clean:
	@rm pokedex-go
