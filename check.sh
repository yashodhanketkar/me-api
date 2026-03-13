#!/bin/bash

# Colors for pretty output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

check_dep() {
    if ! command -v $1 &>/dev/null; then
        echo -e "${RED}✘ $1 is not installed.${NC} $2"
        return 1
    else
        echo -e "${GREEN}✔ $1 is installed.${NC}"
        return 0
    fi
}

echo "Checking dev requirements..."

# 1. Check Go
check_dep "go" "Install it from https://go.dev"
# 2. Check UPX (since your Makefile uses it)
check_dep "upx" "Install via 'sudo apt install upx' or 'brew install upx'"
# 3. Check Docker (optional, if you use it for Mongo)
check_dep "docker" "Needed for local database containers."

# 4. Check for .env file
if [ ! -f .env ]; then
    echo -e "${RED}✘ .env file missing.${NC} Creating from template..."
    cp .env.example .env 2>/dev/null || touch .env
fi

echo "Setup check complete."
