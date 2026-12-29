include .env
export

.PHONY: test
test:
	TF_ACC=1 go test ./...
	
API_DIR ?= ../udoma/api

.PHONY: generate-client
generate-client:
	rm -rf gen && mkdir -p gen/
	rm -rf api/v1 && mkdir -p api/v1/spec
	cp $(API_DIR)/*.yml api/v1/spec/
	docker run --rm \
		-v "${PWD}/api/v1/spec:/local/api:ro" \
		-v "${PWD}/gen:/local/gen" \
		-v "${PWD}/templates:/templates" \
		-u "$(shell id -u):$(shell id -g)" \
		openapitools/openapi-generator-cli:v7.8.0 generate -g go --additional-properties=enumClassPrefix=true \
		-c /templates/config-go.yaml \
		-i /local/api/udoma-openapi.yml \
		-o /local/gen \
		--additional-properties=packageName=v1
	rm -rf gen/go.*  gen/git_push.sh gen/test gen/docs gen/*_partial.go
	cp -R gen/* api/v1
	rm -rf gen api/v1/spec api/v1/api
	go fmt ./... && go vet ./...


.PHONY: sanitize
sanitize:
	go fmt ./...
	go vet ./...

.PHONY: generate-docs
generate-docs:
	tfplugindocs generate

.PHONY: build
build:
	CGO_ENABLED=0 GOARCH=amd64 GOOS=linux go build -installsuffix cgo -ldflags "-X main.version=${VERSION} -X main.builddate=`date -u +.%Y%m%d.%H%M%S` -s -w" -o terraform-provider-udoma main.go

.PHONY: build-arm64
build-arm64:
	CGO_ENABLED=0 GOARCH=arm64 GOOS=darwin go build -installsuffix cgo -ldflags "-X main.version=${VERSION} -X main.builddate=`date -u +.%Y%m%d.%H%M%S` -s -w" -o terraform-provider-udoma main.go
