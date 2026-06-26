.PHONY: build run install uninstall clean help

BIN_NAME := pylon
INSTALL_DIR := $(HOME)/.local/bin

build:
	go build -o $(BIN_NAME) ./cmd/pylon/

run:
	go run ./cmd/pylon/ $(ARGS)

install:
	@mkdir -p $(INSTALL_DIR)
	@cd /tmp && cp -r $(CURDIR) /tmp/pylon-build && cd /tmp/pylon-build && go build -o $(INSTALL_DIR)/$(BIN_NAME) ./cmd/pylon/ && rm -rf /tmp/pylon-build
	@echo "Installed $(BIN_NAME) to $(INSTALL_DIR)/$(BIN_NAME)"

install-bin:
	@mkdir -p $(1)
	@cp $(BIN_NAME) $(1)/$(BIN_NAME)
	@echo "Installed $(BIN_NAME) to $(1)/$(BIN_NAME)"

uninstall:
	@rm -f $(INSTALL_DIR)/$(BIN_NAME)
	@echo "Uninstalled $(BIN_NAME)"

clean:
	go clean
	rm -f $(BIN_NAME)

help:
	@echo "Targets:"
	@echo "  build       - Build the pylon binary"
	@echo "  run         - Run pylon (use ARGS=\"<args>\")"
	@echo "  install     - Install to $(INSTALL_DIR)"
	@echo "  uninstall   - Remove from $(INSTALL_DIR)"
	@echo "  clean       - Remove build artifacts"
