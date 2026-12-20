FUZZTIME ?= 30s
PARALLEL ?= 2
PKG ?= ./...

# make fuzz [PKG='./core/... ./tx'] [FUZZTIME=10s] [JOBS=8] [PARALLEL=2] [RUN='^FuzzHash$$']
.PHONY: fuzz
fuzz:
	@FUZZTIME=$(FUZZTIME) PARALLEL=$(PARALLEL) $(if $(JOBS),JOBS=$(JOBS)) $(if $(RUN),RUN='$(RUN)') scripts/fuzz.sh $(PKG)
