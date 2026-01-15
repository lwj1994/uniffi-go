#!/bin/bash

# =============================================================================
# uniffi-go Universal Native Sync Script (Flat Mode)
# =============================================================================

LIB_NAME=""
GO_SRC_DIR=""
TARGET_DIR="."

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

usage() {
    echo -e "${YELLOW}Usage:${NC} $0 -n <lib_name> -s <go_src> [-t <target_dir>]"
    echo ""
    echo "Builds Go libraries and syncs them directly into the target directory's platform folders."
}

# Parse flags
while [[ $# -gt 0 ]]; do
    case $1 in
        -n|--name) LIB_NAME="$2"; shift 2 ;;
        -s|--src)  GO_SRC_DIR="$2"; shift 2 ;;
        -t|--target) TARGET_DIR="$2"; shift 2 ;;
        *) shift ;;
    esac
done

if [ -z "$LIB_NAME" ] || [ -z "$GO_SRC_DIR" ]; then
    usage; exit 1
fi

# Path resolution
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUILD_GO="$SCRIPT_DIR/build-go.sh"
TARGET_DIR="$(cd "$TARGET_DIR" && pwd)"
TEMP_BUILD_DIR="$TARGET_DIR/build/temp_native_sync"

echo -e "${BLUE}Step 1: Building native libraries...${NC}"
$BUILD_GO -n "$LIB_NAME" -s "$GO_SRC_DIR" -o "$TEMP_BUILD_DIR" all

# --- Sync Logic: Flattened ---
# It will copy build/android/* to $TARGET_DIR/android/ and so on.

sync_dir() {
    local platform_src="$1"
    local platform_dest="$2"
    
    if [ -d "$platform_src" ]; then
        echo -e "${BLUE}Syncing to $platform_dest...${NC}"
        mkdir -p "$platform_dest"
        # Using -R and ensuring we don't create nested folders if dest exists
        cp -R "$platform_src/." "$platform_dest/"
        echo "  -> OK: $platform_dest"
    fi
}

sync_dir "$TEMP_BUILD_DIR/android" "$TARGET_DIR/android"
sync_dir "$TEMP_BUILD_DIR/macos" "$TARGET_DIR/macos"
sync_dir "$TEMP_BUILD_DIR/ios" "$TARGET_DIR/ios"

# Windows (if exists)
sync_dir "$TEMP_BUILD_DIR/windows" "$TARGET_DIR/windows"

# --- macOS Entitlements Patch ---
if [ -d "$TARGET_DIR/macos" ]; then
    echo -e "${BLUE}Step 3: Checking for macOS Entitlements...${NC}"
    PLIST_BUDDY="/usr/libexec/PlistBuddy"
    find "$TARGET_DIR/macos" -name "*.entitlements" | while read -r ENT; do
        echo "  -> Patching $(basename "$ENT")"
        $PLIST_BUDDY -c "Add :com.apple.security.cs.disable-library-validation bool true" "$ENT" 2>/dev/null || $PLIST_BUDDY -c "Set :com.apple.security.cs.disable-library-validation true" "$ENT"
        $PLIST_BUDDY -c "Set :com.apple.security.app-sandbox false" "$ENT" 2>/dev/null
    done
fi

echo -e "\n${GREEN}Successfully synced native libraries to: $TARGET_DIR${NC}"
