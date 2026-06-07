AWS_REGION   ?= ap-southeast-1
AWS_ACCOUNT  ?= $(shell aws sts get-caller-identity --query Account --output text)
ECR_REPO     ?= url-shortener-backend
IMAGE_TAG    ?= $(shell git rev-parse --short HEAD)
ECR_REGISTRY  = $(AWS_ACCOUNT).dkr.ecr.$(AWS_REGION).amazonaws.com/$(ECR_REPO)
FULL_IMAGE    = $(ECR_REGISTRY)/$(ECR_REPO):$(IMAGE_TAG)
LATEST_IMAGE  = $(ECR_REGISTRY)/$(ECR_REPO):latest

.PHONY: build push

build:
	podman build --platform linux/amd64 -t $(ECR_REPO):$(IMAGE_TAG) -t $(ECR_REPO):latest .

push: build
	aws ecr get-login-password --region $(AWS_REGION) | podman login --username AWS --password-stdin $(ECR_REGISTRY)
	podman tag $(ECR_REPO):$(IMAGE_TAG) $(FULL_IMAGE)
	podman tag $(ECR_REPO):latest $(LATEST_IMAGE)
	podman push $(FULL_IMAGE)
	podman push $(LATEST_IMAGE)
