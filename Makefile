BINARY_NAME = go-ddns
BUILD_DIR = bin
INSTALL_DIR = /usr/local/bin
CONFIG_DIR = /etc/go-ddns
SYSTEMD_DIR = /etc/systemd/system

.PHONY: build install etc systemd

all: install etc systemd

build:
	@echo ">> Building $(BINARY_NAME) to $(BUILD_DIR)/$(BINARY_NAME)"
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .

install: build
	@echo ">> Installing $(BINARY_NAME) to $(INSTALL_DIR)"
	cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)

etc:
	@echo ">> Installing $(BINARY_NAME) config and zonefile to $(CONFIG_DIR)"
	mkdir -p $(CONFIG_DIR)
	cp ./etc/config.yaml.example $(CONFIG_DIR)/config.yaml
	cp ./etc/zone.yaml.example $(CONFIG_DIR)/zone.yaml

systemd:
	@echo ">> Installing systemd service to $(SYSTEMD_DIR)/$(BINARY_NAME).service"
	cp ./systemd/$(BINARY_NAME).service $(SYSTEMD_DIR)/$(BINARY_NAME).service
