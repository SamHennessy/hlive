# Developer helpers

.PHONY: test
test:
	go test ./...
	cd hlivewails && go test ./...
	cd hlivedocs && go test ./...
	cd hlivedocs/examples/editor && go test ./...
	cd hlivedocs/examples/tips && go test ./...
	cd hlivedocs/examples/todo && go test ./...

.PHONY: install-test
install-test:
	go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps

.PHONY: install-dev
install-dev:
	go install mvdan.cc/gofumpt@latest

.PHONY: format
format:
	go mod tidy
	cd hlivewails && go mod tidy
	cd hlivedocs && go mod tidy
	cd hlivedocs/examples/editor && go mod tidy
	cd hlivedocs/examples/tips && go mod tidy
	cd hlivedocs/examples/todo && go mod tidy
	gofumpt -l -w ./

# Run static code analysis
.PHONY: lint
lint:
	golangci-lint run
