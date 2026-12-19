BINARY := webhook-service
BUILD_DIR := bin
IMAGE := gitea-jenkins-webhook
GO_FILES := $(shell find . -name '*.go' -not -path "./vendor/*")
