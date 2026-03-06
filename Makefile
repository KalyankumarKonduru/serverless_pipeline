GOOS    := linux
GOARCH  := arm64
STAGE   ?= staging
BUCKET  ?= serverless-pipeline-deploy-$(STAGE)
STACK   := serverless-pipeline-$(STAGE)
REGION  ?= us-east-1

BINS    := webhook imgproc
BUILD   := build

.PHONY: all build test lint clean deploy package upload $(BINS)

all: lint test build

build: $(BINS)

$(BINS):
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=0 \
		go build -tags lambda.norpc -ldflags="-s -w" \
		-o $(BUILD)/$@/bootstrap ./cmd/$@/
	cd $(BUILD)/$@ && zip -j ../lambda-$@.zip bootstrap

test:
	go test -v -race -cover ./...

lint:
	go vet ./...

clean:
	rm -rf $(BUILD)

package: build
	@echo "Lambda zips ready in $(BUILD)/"

upload: package
	aws s3 cp $(BUILD)/lambda-webhook.zip s3://$(BUCKET)/lambda/webhook.zip --region $(REGION)
	aws s3 cp $(BUILD)/lambda-imgproc.zip s3://$(BUCKET)/lambda/imgproc.zip --region $(REGION)

deploy: upload
	aws cloudformation deploy \
		--template-file infra/templates/main.yaml \
		--stack-name $(STACK) \
		--parameter-overrides file://infra/params/$(STAGE).json \
		--capabilities CAPABILITY_NAMED_IAM \
		--region $(REGION)

deploy-staging:
	$(MAKE) deploy STAGE=staging

deploy-prod:
	$(MAKE) deploy STAGE=production
