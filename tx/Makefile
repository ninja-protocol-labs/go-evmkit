FUZZTIME ?= 30s
PARALLEL ?= 2

.PHONY: fuzz
fuzz:
	@FUZZTIME=$(FUZZTIME) PARALLEL=$(PARALLEL) $(if $(JOBS),JOBS=$(JOBS)) "$(dir $(shell go env GOMOD))scripts/fuzz.sh" .
