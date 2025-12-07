# Makefile — builds multiplataforma amb estructura per plataforma
# S'executa des de WSL (Linux)

# Directori base de sortida
BINDIR := bin

# Paquets dels binaris
PKG_FS    := ./cmd/nano-fs
PKG_CACHE := ./cmd/nano-cache

# Plataformes
LINUX_DIR   := $(BINDIR)/linux-amd64
WINDOWS_DIR := $(BINDIR)/windows-amd64

.PHONY: all build-linux build-windows build-all clean tree

# Per defecte: build Linux
all: build-linux

# Crea carpetes necessàries
$(LINUX_DIR):
	mkdir -p $(LINUX_DIR)

$(WINDOWS_DIR):
	mkdir -p $(WINDOWS_DIR)

# --- Builds per Linux (amd64) ---
build-linux: GOOS=linux
build-linux: GOARCH=amd64
build-linux: CGO_ENABLED=0
build-linux: $(LINUX_DIR)
	go build -o $(LINUX_DIR)/nano-fs $(PKG_FS)
	go build -o $(LINUX_DIR)/nano-cache $(PKG_CACHE)

# --- Builds per Windows (amd64) ---
build-windows: GOOS=windows
build-windows: GOARCH=amd64
build-windows: CGO_ENABLED=0
build-windows: $(WINDOWS_DIR)
	go build -o $(WINDOWS_DIR)/nano-fs.exe $(PKG_FS)
	go build -o $(WINDOWS_DIR)/nano-cache.exe $(PKG_CACHE)

# --- Build tota la multiplataforma ---
build-all: build-linux build-windows
	@echo "Build complet! Binaris a ./bin/"

# --- Esborrar sortida ---
clean:
	rm -rf $(BINDIR)

# --- Veure estructura ---
tree:
	tree $(BINDIR)
