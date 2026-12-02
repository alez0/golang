MODULE ?= 01-fundamentals
TEST   ?=

.PHONY: help list test test-one test-all race fmt vet clean

help:
	@echo "make list                          list every problem"
	@echo "make test MODULE=02-strings        run one module"
	@echo "make test-one MODULE=02-strings TEST=TestIsAnagram"
	@echo "make test-all                      run everything"
	@echo "make race                          concurrency module with -race"

list:
	@find . -name '*.md' -not -name 'README.md' -not -name 'PROGRESS.md' \
		-not -path './18-interview-mock/*' | sed 's|^\./||' | sort

test:
	go test ./$(MODULE)/ -count=1 -v

test-one:
	go test ./$(MODULE)/ -count=1 -run '^$(TEST)$$' -v

test-all:
	go test ./... -count=1

race:
	go test ./16-concurrency/ -count=1 -race -v

fmt:
	gofmt -l -w .

vet:
	go vet ./...

clean:
	go clean -testcache
