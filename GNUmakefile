default: build

build:
	go build -v ./...

install:
	go install -v ./...

lint:
	go vet ./...

generate:
	go generate ./...

test:
	go test -count=1 ./...

testacc:
	TF_ACC=1 go test -v -count=1 -timeout 15m ./...

.PHONY: build install lint generate test testacc
