# Tip: Makefiles need real tab characters for indentation.
.PHONY: build run test vet check clean

build:
	go build -o bin/leviathan ./cmd/leviathan

run:
	go run ./cmd/leviathan $(ARGS)

test:
	go test ./...

vet:
	go vet ./...

# Run before every commit.
check: vet test build

clean:
	rm -rf bin dist
