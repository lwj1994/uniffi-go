#!/bin/bash

# =============================================================================
# uniffi-go Universal Build Script (Ref: gomobile strategy)
# =============================================================================

LIB_NAME=""
GO_SRC_DIR=""
OUTPUT_DIR="$(pwd)/build" # 总是使用启动脚本时的当前目录作为 base

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

usage() {
    echo -e "${YELLOW}Usage:${NC} $0 -n <lib_name> -s <src_dir> [platform]"
    echo "Platforms: macos, android, ios, windows, all"
}

# Parse flags
while [[ $# -gt 0 ]]; do
    case $1 in
        -n|--name) LIB_NAME="$2"; shift 2 ;;
        -s|--src)  GO_SRC_DIR="$2"; shift 2 ;;
        -o|--out)
            mkdir -p "$2"
            OUTPUT_DIR="$(cd "$2" && pwd)"
            shift 2
            ;;
        macos|android|ios|windows|all) PLATFORM="$1"; shift ;;
        *) shift ;;
    esac
done

if [ -z "$LIB_NAME" ] || [ -z "$GO_SRC_DIR" ] || [ -z "$PLATFORM" ]; then
    usage; exit 1
fi

# 核心修复：将 GO_SRC_DIR 转换为绝对路径，并获取所在目录
ABS_SRC_DIR=$(cd "$GO_SRC_DIR" && pwd)
PROJECT_ROOT=$(pwd)

# --- NDK Environment (gomobile-like) ---
setup_ndk() {
    if [ -z "$ANDROID_NDK_HOME" ]; then
        # Detect common Mac paths
        for p in "$HOME/Library/Android/sdk/ndk-bundle" "$HOME/Library/Android/sdk/ndk/"*; do
            if [ -d "$p" ]; then ANDROID_NDK_HOME="$p"; break; fi
        done
    fi

    if [ -z "$ANDROID_NDK_HOME" ]; then
        echo -e "${RED}Error: ANDROID_NDK_HOME not found.${NC}"
        exit 1
    fi

    API=21
    HOST_OS="darwin-x86_64" # Mac env
    TOOLCHAIN="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/$HOST_OS/bin"
}

# --- Build Engine ---
# 重要：在 src 目录下执行 go build，避免 module 冲突
run_go_build() {
    local target_out="$1"
    local go_os="$2"
    local go_arch="$3"
    
    echo "  -> Building $go_os/$go_arch..."
    
    # 切换进源代码目录
    pushd "$ABS_SRC_DIR" > /dev/null
    
    CGO_ENABLED=1 GOOS="$go_os" GOARCH="$go_arch" \
    go build -ldflags="-s -w" -trimpath -buildmode=c-shared -o "$target_out" .
    
    # 删除生成的头文件 (ffi 场景不需要)
    rm -f "${target_out%.so}.h" "${target_out%.dylib}.h" "${target_out%.dll}.h" "${target_out%.a}.h"
    
    popd > /dev/null
}

build_android() {
    echo -e "${BLUE}Building for Android (NDK)...${NC}"
    setup_ndk
    
    # ABI List: ABI:ARCH:PREFIX
    local abis=("arm64-v8a:arm64:aarch64-linux-android" "armeabi-v7a:arm:armv7a-linux-androideabi" "x86_64:amd64:x86_64-linux-android")

    for item in "${abis[@]}"; do
        IFS=':' read -r abi arch prefix <<< "$item"
        
        local out_dir="$OUTPUT_DIR/android/jniLibs/$abi"
        mkdir -p "$out_dir"
        
        # 指向 NDK Clang
        export CC="$TOOLCHAIN/${prefix}${API}-clang"
        export CXX="$TOOLCHAIN/${prefix}${API}-clang++"
        
        run_go_build "$out_dir/lib${LIB_NAME}.so" "android" "$arch"
    done
}

build_macos() {
    echo -e "${BLUE}Building for macOS (arm64)...${NC}"
    mkdir -p "$OUTPUT_DIR/macos"
    run_go_build "$OUTPUT_DIR/macos/lib${LIB_NAME}.dylib" "darwin" "arm64"
}

build_ios() {
    echo -e "${BLUE}Building iOS XCFramework...${NC}"
    local IOS_DIR="$OUTPUT_DIR/ios_build"
    mkdir -p "$IOS_DIR/device/Headers" "$IOS_DIR/simulator/Headers"
    
    # 1. Build for Device (arm64)
    echo "  -> Building iOS Device (arm64)..."
    pushd "$ABS_SRC_DIR" > /dev/null
    CGO_ENABLED=1 GOOS=ios GOARCH=arm64 \
    go build -ldflags="-s -w" -trimpath -buildmode=c-archive -o "$IOS_DIR/device/lib${LIB_NAME}.a" .
    # 移动头文件到标准目录
    mv "$IOS_DIR/device/lib${LIB_NAME}.h" "$IOS_DIR/device/Headers/"
    popd > /dev/null

    # 2. Build for Simulator (arm64)
    echo "  -> Building iOS Simulator (arm64)..."
    local SIM_SDK_PATH=$(xcrun --sdk iphonesimulator --show-sdk-path)
    local CLANG=$(xcrun --sdk iphonesimulator -f clang)
    local COMMON_FLAGS="-isysroot $SIM_SDK_PATH -miphonesimulator-version-min=11.0"
    
    pushd "$ABS_SRC_DIR" > /dev/null
    CGO_ENABLED=1 GOOS=ios GOARCH=arm64 \
    CC="$CLANG" CGO_CFLAGS="$COMMON_FLAGS -arch arm64" CGO_LDFLAGS="$COMMON_FLAGS -arch arm64" \
    go build -ldflags="-s -w" -trimpath -buildmode=c-archive -o "$IOS_DIR/simulator/lib${LIB_NAME}.a" .
    # 移动头文件到标准目录
    mv "$IOS_DIR/simulator/lib${LIB_NAME}.h" "$IOS_DIR/simulator/Headers/"
    popd > /dev/null

    # 3. Create XCFramework
    echo "  -> Creating XCFramework..."
    rm -rf "$OUTPUT_DIR/ios/${LIB_NAME}.xcframework"
    mkdir -p "$OUTPUT_DIR/ios"
    
    xcodebuild -create-xcframework \
        -library "$IOS_DIR/device/lib${LIB_NAME}.a" \
        -headers "$IOS_DIR/device/Headers" \
        -library "$IOS_DIR/simulator/lib${LIB_NAME}.a" \
        -headers "$IOS_DIR/simulator/Headers" \
        -output "$OUTPUT_DIR/ios/${LIB_NAME}.xcframework" > /dev/null

    # Cleanup temp build files
    rm -rf "$IOS_DIR"
    echo -e "${GREEN}Created: $OUTPUT_DIR/ios/${LIB_NAME}.xcframework${NC}"
}

# --- Execution ---
case $PLATFORM in
    "macos") build_macos ;;
    "android") build_android ;;
    "ios") build_ios ;;
    "ios-sim") build_ios_sim ;;
    "all") build_macos; build_android; build_ios; build_ios_sim ;;
esac

echo -e "\n${GREEN}Success! Artifacts: $OUTPUT_DIR${NC}"
