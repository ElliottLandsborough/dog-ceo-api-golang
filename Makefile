# make deploy
# -- OR --
# make ENVIRONMENT=production deploy
ENVSWITCH = dev
ifeq ("$(ENVIRONMENT)","production")
	ENVSWITCH = prod
endif

# The function runs on arm64 (see template.yaml). Override for other
# targets, e.g. make GOARCH=amd64 compile.
GOARCH ?= arm64
STACK = dog-ceo-api-golang-$(ENVSWITCH)-sam

.PHONY: compile deps lint test clean start deploy build fullstart

compile:
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -tags lambda.norpc -o bin/api/bootstrap ./app/controllers/api

deps:
	go mod download

lint:
	@test -z "$$(gofmt -l .)" || { echo "Files need gofmt:"; gofmt -l .; exit 1; }
	go vet ./...

test:
	go test -v ./... -race -coverprofile=coverage.txt -covermode=atomic

clean:
	rm -rf ./bin/api

start:
	sam local start-api
	# sam local start-api --env-vars environment_variables.json

# sam deploy uploads bin/api itself, so there is no separate package step.
deploy: clean lint test compile
	sam deploy --template-file template.yaml --s3-bucket $(STACK) --stack-name $(STACK) --capabilities CAPABILITY_IAM --no-fail-on-empty-changeset

build: lint test compile

fullstart: clean compile test start
