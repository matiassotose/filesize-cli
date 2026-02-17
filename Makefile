BINARY_NAME=filesize-cli
INSTALL_PATH=/usr/local/bin

.PHONY: all build clean install uninstall

all: build

build:
	go build -o $(BINARY_NAME) main.go

clean:
	go clean
	rm -f $(BINARY_NAME)

install: build
	@echo "Installing to $(INSTALL_PATH)... (may require sudo)"
	cp $(BINARY_NAME) $(INSTALL_PATH)

uninstall:
	rm -f $(INSTALL_PATH)/$(BINARY_NAME)
