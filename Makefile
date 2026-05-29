# https://clarkgrubb.com/makefile-style-guide
MAKEFLAGS     += --warn-undefined-variables
SHELL         := bash
.SHELLFLAGS   := -eu -o pipefail -c
.DEFAULT_GOAL := all
.DELETE_ON_ERROR:
.SUFFIXES:

GO            ?= go
MAKEFILE_DIR  := $(abspath $(dir $(abspath $(lastword $(MAKEFILE_LIST)))))

# https://tensin.name/blog/makefile-escaping.html
define noexpand
    ifeq ($$(origin $(1)),environment)
        $(1) := $$(value $(1))
    else ifeq ($$(origin $(1)),environment override)
        $(1) := $$(value $(1))
    else ifeq ($$(origin $(1)),command line)
        override $(1) := $$(value $(1))
    endif
endef

$(eval $(call noexpand,GO))

escape         = $(subst ','\'',$(1))
squote         = '$(call escape,$(1))'

.PHONY: all
all: test build

.PHONY: test
test:
	$(call squote,$(GO)) test -C $(call squote,$(MAKEFILE_DIR)) -cover ./...

.PHONY: build
build:
	$(call squote,$(GO)) build -C $(call squote,$(MAKEFILE_DIR)) ./...
