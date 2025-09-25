# Makefile
.PHONY: all test lint build

DEPLOY_TAG ?= v1.0.10
# DEPLOY_TAG ?= ukdong_test

# For Deploy
image:
	@echo Build Dockerfile
	@docker buildx build --push --platform=linux/amd64 -f Dockerfile -t a81110/reserve:back-${DEPLOY_TAG} .