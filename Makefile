SHELL := /bin/bash

.DEFAULT_GOAL := all

include makefiles/variables.mk
include makefiles/build.mk
include makefiles/test.mk
include makefiles/run.mk
include makefiles/docker.mk
include makefiles/e2e.mk
