#!/bin/sh
#
# Docxer Installer
# Installs crawl, index, ctl, serve, mcp binaries system-wide.
#
# Usage:
#   curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh
#   curl -sfL ... | sh -s -- --prefix /opt/docxer
#   curl -sfL ... | sh -s -- --from-source
#   curl -sfL ... | sh -s -- --uninstall
#   curl -sfL ... | sh -s -- --version v1.0.0
#   curl -sfL ... | sh -s -- --help

set -eu

REPO="neowspack/docxer"
BINARIES="crawl index ctl serve mcp"
DEFAULT_PREFIX="/usr/local/bin/docxer"
DOWNLOAD_BASE="https://github.com/${REPO}/releases/latest/download"

if command -v basename >/dev/null 2>&1; then
    _me="$(basename "$0")"
else
    _me="$0"
fi

SCRIPT_DIR=""
PROJECT_DIR=""
if [ -n "${BASH_SOURCE-}" ] && [ "${BASH_SOURCE}" != "${_me}" ]; then
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE}")" 2>/dev/null && pwd || true)"
elif [ -n "${BASH_SOURCE-}" ]; then
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE}")" 2>/dev/null && pwd || true)"
elif [ "$_me" != "sh" ] && [ "$_me" != "bash" ] && [ "$_me" != "dash" ]; then
    SCRIPT_DIR="$(cd "$(dirname "$0")" 2>/dev/null && pwd || true)"
fi
if [ -n "$SCRIPT_DIR" ]; then
    PROJECT_DIR="$(cd "$SCRIPT_DIR/.." 2>/dev/null && pwd || true)"
fi

if [ -n "${SUDO_USER-}" ]; then
    REAL_USER="$SUDO_USER"
    case "$(uname -s)" in
        Darwin)
            REAL_HOME="$(dscl . -read "/Users/$REAL_USER" NFSHomeDirectory 2>/dev/null | awk '{print $2}')"
            ;;
        *)
            REAL_HOME="$(getent passwd "$REAL_USER" 2>/dev/null | cut -d: -f6)"
            ;;
    esac
    if [ -z "$REAL_HOME" ]; then
        REAL_HOME="${HOME-}"
    fi
else
    REAL_USER="$(whoami)"
    REAL_HOME="${HOME-}"
fi

if [ -t 1 ]; then
    RED='\033[0;31m'
    GREEN='\033[0;32m'
    YELLOW='\033[1;33m'
    BOLD='\033[1m'
    NC='\033[0m'
else
    RED=''
    GREEN=''
    YELLOW=''
    BOLD=''
    NC=''
fi

PREFIX="$DEFAULT_PREFIX"
UNINSTALL="false"
FROM_SOURCE="false"
SHOW_HELP="false"
VERSION="latest"

while [ $# -gt 0 ]; do
    case "$1" in
        --prefix) PREFIX="$2"; shift 2 ;;
        --prefix=*) PREFIX="${1#*=}"; shift ;;
        --uninstall) UNINSTALL="true"; shift ;;
        --from-source) FROM_SOURCE="true"; shift ;;
        --version) VERSION="$2"; shift 2 ;;
        --version=*) VERSION="${1#*=}"; shift ;;
        --help|-h) SHOW_HELP="true"; shift ;;
        *)
            echo "Unknown option: $1" >&2
            echo "Use --help for usage." >&2
            exit 1
            ;;
    esac
done

if [ "$SHOW_HELP" = "true" ]; then
    cat <<'HELPEOF'
Docxer Installer

Installs crawl, index, ctl, serve, mcp binaries system-wide.

USAGE:
    install.sh [OPTIONS]

OPTIONS:
    --prefix <dir>     Install binaries to <dir> (default: /usr/local/bin/docxer)
    --from-source      Build from Go source instead of downloading
    --version <ver>    Download specific version tag (default: latest)
    --uninstall        Remove all installed files
    --help, -h         Show this help

EXAMPLES:
    curl -sfL https://raw.githubusercontent.com/neowspack/docxer/main/install/install.sh | sh
    curl -sfL ... | sh -s -- --prefix /opt/docxer
    curl -sfL ... | sh -s -- --from-source
    curl -sfL ... | sh -s -- --uninstall
HELPEOF
    exit 0
fi

info()  { printf "${YELLOW}  INFO${NC} %s\n" "$*"; }
ok()    { printf "${GREEN}   OK${NC} %s\n" "$*"; }
err()   { printf "${RED} FAIL${NC} %s\n" "$*" >&2; }
header(){ printf "\n${BOLD}=== %s ===${NC}\n" "$*"; }

prompt_yield() {
    local msg="$1" answer
    printf "${YELLOW}  ???${NC} %s [y/N] " "$msg"
    read -r answer
    case "$answer" in
        y|Y|yes|YES|Yes) return 0 ;;
        *) return 1 ;;
    esac
}

cleanup() {
    if [ -n "${TMP_DIR-}" ] && [ -d "$TMP_DIR" ]; then
        rm -rf "$TMP_DIR"
    fi
    if [ -n "${TMP_SITES-}" ] && [ -f "$TMP_SITES" ]; then
        rm -f "$TMP_SITES"
    fi
}
trap cleanup EXIT

detect_os_arch() {
    local os arch
    case "$(uname -s)" in
        Linux)  os="linux" ;;
        Darwin) os="darwin" ;;
        *)      err "Unsupported OS: $(uname -s)"; exit 1 ;;
    esac
    case "$(uname -m)" in
        x86_64|amd64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *)      err "Unsupported arch: $(uname -m)"; exit 1 ;;
    esac
    echo "${os}_${arch}"
}

check_prereqs() {
    local missing=0
    if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
        err "Need curl or wget"
        missing=1
    fi
    if ! command -v tar >/dev/null 2>&1; then
        err "Need tar"
        missing=1
    fi
    if [ "$FROM_SOURCE" = "true" ] && ! command -v go >/dev/null 2>&1; then
        err "--from-source requires Go but 'go' not found in PATH"
        missing=1
    fi
    if ! command -v sudo >/dev/null 2>&1; then
        err "Need sudo for system-wide install"
        missing=1
    fi
    return $missing
}

download_file() {
    local url="$1" out="$2"
    if command -v curl >/dev/null 2>&1; then
        curl -sfL "$url" -o "$out"
    else
        wget -q "$url" -O "$out"
    fi
}

build_from_source() {
    header "Building from source"
    TMP_DIR="$(mktemp -d)"

    if [ -n "$PROJECT_DIR" ] && [ -f "$PROJECT_DIR/go.mod" ]; then
        info "Building in project directory: $PROJECT_DIR"
        (cd "$PROJECT_DIR" && go build -o "$TMP_DIR/crawl" ./cmd/crawl/ && \
         go build -o "$TMP_DIR/index"  ./cmd/index/ && \
         go build -o "$TMP_DIR/ctl"    ./cmd/ctl/ && \
         go build -o "$TMP_DIR/serve"  ./cmd/serve/ && \
         go build -o "$TMP_DIR/mcp"    ./cmd/mcp/) || {
            err "Build failed"
            exit 1
        }
    else
        info "Downloading module and building with 'go install'"
        export GOPATH="$TMP_DIR/gopath"
        export GOBIN="$TMP_DIR"
        mkdir -p "$GOPATH"
        local pkg="github.com/${REPO}/cmd/..."
        if [ "$VERSION" != "latest" ]; then
            pkg="${pkg}@${VERSION}"
        else
            pkg="${pkg}@latest"
        fi
        GOFLAGS="-mod=mod" go install "$pkg" || {
            err "go install failed"
            exit 1
        }
        if [ -d "$TMP_DIR/gopath/bin" ]; then
            for _b in crawl index ctl serve mcp; do
                [ -f "$TMP_DIR/gopath/bin/$_b" ] && cp "$TMP_DIR/gopath/bin/$_b" "$TMP_DIR/$_b"
            done
        fi
        for _b in crawl index ctl serve mcp; do
            if [ ! -f "$TMP_DIR/$_b" ]; then
                err "Binary '$_b' not produced by build"
                exit 1
            fi
        done
    fi
    INSTALL_BINARIES="$TMP_DIR"
}

download_prebuilt() {
    local os_arch="$1"
    header "Downloading prebuilt binaries"
    TMP_DIR="$(mktemp -d)"

    local archive="docxer_${os_arch}.tar.gz"
    local url="${DOWNLOAD_BASE}/${archive}"
    local sha_url="${url}.sha256"

    info "Downloading ${url}"
    download_file "$url" "$TMP_DIR/$archive"

    if download_file "$sha_url" "$TMP_DIR/${archive}.sha256" 2>/dev/null; then
        info "Verifying SHA256 checksum"
        local expected actual
        expected="$(awk '{print $1}' "$TMP_DIR/${archive}.sha256")"
        if command -v sha256sum >/dev/null 2>&1; then
            actual="$(sha256sum "$TMP_DIR/$archive" | awk '{print $1}')"
        elif command -v shasum >/dev/null 2>&1; then
            actual="$(shasum -a256 "$TMP_DIR/$archive" | awk '{print $1}')"
        else
            info "No sha256sum/shasum tool, skipping verification"
            actual="$expected"
        fi
        if [ "$expected" != "$actual" ]; then
            err "Checksum mismatch"
            err "  Expected: $expected"
            err "  Actual:   $actual"
            exit 1
        fi
        ok "Checksum verified"
    else
        info "No checksum file, skipping verification"
    fi

    tar -xzf "$TMP_DIR/$archive" -C "$TMP_DIR" || {
        err "Failed to extract archive"
        exit 1
    }

    for _b in crawl index ctl serve mcp; do
        if [ ! -f "$TMP_DIR/$_b" ] && [ ! -f "$TMP_DIR/bin/$_b" ]; then
            err "Binary '$_b' not found in archive"
            exit 1
        fi
    done

    if [ -d "$TMP_DIR/bin" ]; then
        INSTALL_BINARIES="$TMP_DIR/bin"
    else
        INSTALL_BINARIES="$TMP_DIR"
    fi
}

install_binaries() {
    header "Installing binaries"

    if [ -d "$PREFIX" ] && [ "$UNINSTALL" = "false" ]; then
        if prompt_yield "Install directory '$PREFIX' exists. Overwrite?"; then
            sudo rm -rf "$PREFIX"
        else
            info "Skipping reinstall"
            return
        fi
    fi

    sudo mkdir -p "$PREFIX"

    for _b in crawl index ctl serve mcp; do
        if [ ! -f "$INSTALL_BINARIES/$_b" ]; then
            err "Binary '$_b' not found at $INSTALL_BINARIES/$_b"
            exit 1
        fi
        sudo cp "$INSTALL_BINARIES/$_b" "$PREFIX/$_b"
        sudo chmod 755 "$PREFIX/$_b"
        ok "Installed $_b"
    done

    info "Creating symlinks in /usr/local/bin"
    for _b in crawl index ctl serve mcp; do
        local link="/usr/local/bin/$_b"
        if [ -L "$link" ] || [ -f "$link" ]; then
            sudo rm -f "$link"
        fi
        sudo ln -sf "$PREFIX/$_b" "$link"
    done
    ok "Symlinks created"
}

install_config() {
    header "Configuring"

    local config_dir="${REAL_HOME}/.config/docxer"
    mkdir -p "$config_dir"

    local sites_src=""

    if [ -n "$PROJECT_DIR" ] && [ -f "$PROJECT_DIR/bin/data/sites.json" ]; then
        sites_src="$PROJECT_DIR/bin/data/sites.json"
    else
        info "Downloading default sites.json"
        local sites_url="https://raw.githubusercontent.com/${REPO}/main/bin/data/sites.json"
        TMP_SITES="$(mktemp)"
        if download_file "$sites_url" "$TMP_SITES" 2>/dev/null; then
            sites_src="$TMP_SITES"
        fi
    fi

    if [ -n "$sites_src" ]; then
        if [ -f "$config_dir/sites.json" ]; then
            if prompt_yield "Overwrite existing $config_dir/sites.json?"; then
                cp "$sites_src" "$config_dir/sites.json"
                chmod 644 "$config_dir/sites.json"
                ok "Copied sites.json"
            else
                info "Keeping existing sites.json"
            fi
        else
            cp "$sites_src" "$config_dir/sites.json"
            chmod 644 "$config_dir/sites.json"
            ok "Copied sites.json"
        fi
    else
        info "Could not obtain sites.json, skipping"
    fi

    local data_dir="${REAL_HOME}/.local/share/docxer"
    if [ ! -f "$config_dir/config.json" ]; then
        cat > "$config_dir/config.json" << CONFIGEOF
{
  "data_dir": "${data_dir}",
  "cache_size": 10,
  "ai": {
    "base_url": "https://opencode.ai/zen/v1/chat/completions",
    "model": "mimo-v2.5-free",
    "api_key": "public",
    "max_retries": 3,
    "batch_size": 5
  },
  "serve": {
    "host": "0.0.0.0",
    "port": 8080
  }
}
CONFIGEOF
        chmod 644 "$config_dir/config.json"
        ok "Created $config_dir/config.json"
    else
        info "Config already exists: $config_dir/config.json"
    fi
}

install_systemd() {
    if [ "$(uname -s)" != "Linux" ]; then
        info "Skipping systemd service (not Linux)"
        return
    fi
    if [ ! -d "/etc/systemd/system" ]; then
        info "Skipping systemd service (not available)"
        return
    fi

    header "Creating systemd service"
    local config_path="${REAL_HOME}/.config/docxer/config.json"
    local serve_bin="${PREFIX}/serve"

    local unit
    unit=$(cat << UNITEOF
[Unit]
Description=Docxer Documentation Server
Documentation=https://github.com/${REPO}
After=network.target

[Service]
Type=simple
User=${REAL_USER}
ExecStart=${serve_bin} --config ${config_path}
Restart=on-failure
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
UNITEOF
)

    if [ -f "/etc/systemd/system/docxer.service" ]; then
        if prompt_yield "Overwrite existing systemd service?"; then
            echo "$unit" | sudo tee /etc/systemd/system/docxer.service > /dev/null
            sudo systemctl daemon-reload
            ok "Updated docxer.service"
        else
            info "Keeping existing service"
        fi
    else
        echo "$unit" | sudo tee /etc/systemd/system/docxer.service > /dev/null
        sudo systemctl daemon-reload
        ok "Created docxer.service"
        info "Start with: sudo systemctl start docxer"
        info "Enable at boot: sudo systemctl enable docxer"
    fi
}

do_uninstall() {
    header "Uninstalling Docxer"

    for _b in crawl index ctl serve mcp; do
        local link="/usr/local/bin/$_b"
        if [ -L "$link" ]; then
            sudo rm -f "$link"
            ok "Removed symlink $link"
        fi
    done

    if [ -d "$PREFIX" ]; then
        sudo rm -rf "$PREFIX"
        ok "Removed $PREFIX"
    fi

    if [ -f "/etc/systemd/system/docxer.service" ]; then
        if prompt_yield "Remove systemd service?"; then
            sudo systemctl stop docxer 2>/dev/null || true
            sudo systemctl disable docxer 2>/dev/null || true
            sudo rm -f "/etc/systemd/system/docxer.service"
            sudo systemctl daemon-reload
            ok "Removed systemd service"
        fi
    fi

    local config_dir="${REAL_HOME}/.config/docxer"
    if [ -d "$config_dir" ]; then
        if prompt_yield "Remove config directory $config_dir?"; then
            rm -rf "$config_dir"
            ok "Removed $config_dir"
        else
            info "Keeping $config_dir"
        fi
    fi

    header "Uninstall complete"
}

do_install() {
    header "Docxer Installer"

    local os_arch
    os_arch="$(detect_os_arch)"
    info "Detected: ${os_arch}, user: ${REAL_USER}"

    check_prereqs || exit 1

    if [ "$FROM_SOURCE" = "true" ]; then
        build_from_source
    else
        download_prebuilt "$os_arch"
    fi

    install_binaries
    install_config
    install_systemd

    header "Install complete"
    ok "Binaries installed in ${PREFIX}"
    ok "Symlinks in /usr/local/bin/"
    ok "Config in ${REAL_HOME}/.config/docxer/"
    info "Run 'serve --help' to verify"
    info "Run 'sudo systemctl start docxer' to start the daemon"
}

if [ "$UNINSTALL" = "true" ]; then
    do_uninstall
else
    do_install
fi
