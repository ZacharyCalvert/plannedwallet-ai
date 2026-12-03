.PHONY: start stop clean build build-api build-frontend build-gateway test itest itest-premium refresh local pdfs

export DATA_DIR ?= data

refresh: stop clean start

start: stop
	mkdir -p $(DATA_DIR)
	docker compose up -d --build

local: stop
	mkdir -p local-data
	DATA_DIR=local-data docker compose up -d --build

clean: stop
	rm -rf ./$(DATA_DIR) 2>/dev/null || (sleep 2 && docker compose down --remove-orphans && (rm -rf ./$(DATA_DIR) 2>/dev/null || docker run --rm -v "$(CURDIR):/work" postgres:16.16 rm -rf "/work/$(DATA_DIR)")) && echo "Cleaned directory"

stop:
	docker compose down --remove-orphans

build: build-api build-frontend build-gateway

build-api:
	docker build -t plannedwallet:local ./backend-api

build-frontend:
	docker build -t plannedwallet-frontend:local ./frontend-ui

build-gateway:
	docker build -t plannedwallet-gateway:local ./nginx-gateway

test:
	make -C backend-api test
	make -C frontend-ui test

itest:
	@SUBSCRIBER_ALWAYS_ON=false $(MAKE) _run_itest

itest-premium:
	@SUBSCRIBER_ALWAYS_ON=true $(MAKE) _run_itest

_run_itest:
	@$(MAKE) refresh
	@status=0; \
	ready=0; \
	for i in $$(seq 1 60); do \
		if curl -sf -H "X-Client-ID: make-itest" http://localhost:8181/api/health >/dev/null 2>&1 \
			&& curl -sf http://localhost:8181 | grep -q "Planned Wallet"; then \
			echo "Local gateway ready at http://localhost:8181"; \
			ready=1; \
			break; \
		fi; \
		echo "Waiting for local gateway ($$i/60)..."; \
		sleep 2; \
	done; \
	if [ "$$ready" -ne 1 ]; then \
		echo "Error: Local gateway failed to become ready within timeout"; \
		docker compose ps; \
		docker compose logs; \
		make clean; \
		exit 1; \
	fi; \
	make -C itests install-browsers && SUBSCRIBER_ALWAYS_ON=$${SUBSCRIBER_ALWAYS_ON:-false} make -C itests test TARGET_SERVER=http://localhost:8181 || status=$$?; \
	if [ "$$status" -ne 0 ]; then \
		docker compose logs || true; \
	fi; \
	make clean || true; \
	exit $$status

pdfs:
	@if [ ! -x itests/.venv/bin/python ]; then $(MAKE) -C itests install; fi
	itests/.venv/bin/python scripts/pdf-generation/generate_pdfs.py
	@echo "Updated PW_TERMS SHA-256:"
	@shasum -a 256 frontend-ui/public/terms-of-use.pdf
	@echo "Updated PW_PRIVACY SHA-256:"
	@shasum -a 256 frontend-ui/public/privacy-and-security-policy.pdf
