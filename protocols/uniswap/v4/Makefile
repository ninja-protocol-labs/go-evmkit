FUZZTIME ?= 30s
PARALLEL ?= 2

.PHONY: fuzz
fuzz:
	@list=$$(go test -list '^Fuzz' .) || { echo "$$list"; exit 1; }; \
	pids=""; \
	for name in $$(echo "$$list" | grep '^Fuzz'); do \
		( \
			echo "=== $$name start ==="; \
			go test -run '^$$' -fuzz "^$${name}\$$" -fuzztime=$(FUZZTIME) -parallel=$(PARALLEL) .; \
			rc=$$?; \
			echo "=== $$name done (exit $$rc) ==="; \
			exit $$rc \
		) & \
		pids="$$pids $$!"; \
	done; \
	status=0; \
	for pid in $$pids; do wait $$pid || status=1; done; \
	exit $$status
