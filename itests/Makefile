.PHONY: test test-api install install-browsers install-browsers-ci clean help

TARGET_SERVER ?= http://localhost:8080
VENV ?= .venv
PYTHON := $(VENV)/bin/python
PIP := $(VENV)/bin/pip
PYTEST := $(VENV)/bin/pytest
PLAYWRIGHT := $(VENV)/bin/playwright
PYTEST_ARGS ?=

help:
	@echo "Integration Test Runner"
	@echo "Usage:"
	@echo "  make install                      - Create virtualenv and install Python dependencies"
	@echo "  make install-browsers             - Install headless Playwright Chromium browser"
	@echo "  make install-browsers-ci          - Install Chromium and Linux OS dependencies (CI)"
	@echo "  make test                         - Run all tests (API + UI E2E)"
	@echo "  make test-api                     - Run API-only tests (skips @pytest.mark.ui)"
	@echo "  make test TARGET_SERVER=<url>     - Run tests against specific server"
	@echo "  make clean                        - Remove virtualenv and cache files"

$(PYTEST):
	python3 -m venv $(VENV)
	$(PIP) install --upgrade pip
	$(PIP) install -r requirements.txt

install: $(PYTEST)

install-browsers: install
	$(PLAYWRIGHT) install chromium

install-browsers-ci: install
	$(PLAYWRIGHT) install --with-deps chromium

test: install
	TARGET_SERVER=$(TARGET_SERVER) $(PYTEST) -v $(PYTEST_ARGS)

test-api: install
	TARGET_SERVER=$(TARGET_SERVER) $(PYTEST) -v -m "not ui" $(PYTEST_ARGS)

clean:
	rm -rf $(VENV) __pycache__ .pytest_cache
