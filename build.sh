#!/bin/bash
set -e

OUTPUT_DIR="./bin"
mkdir -p "$OUTPUT_DIR"

TARGET_OS="linux"
TARGET_ARCH="amd64"
EXT=""

declare -A SERVICES=(
  ["gateway"]="internal/gateway/cmd/main.go"
  ["register"]="internal/register/cmd/main.go"
  ["user"]="internal/user/cmd/main.go"
  ["chat"]="internal/chat/cmd/main.go"
  ["group"]="internal/group/cmd/main.go"
)

build_service() {
  local name=$1
  local src=${SERVICES[$name]}
  if [ -z "$src" ]; then
    echo "未知服务: $name"
    exit 1
  fi
  local out="$OUTPUT_DIR/$name$EXT"
  echo "正在构建 $name (GOOS=$TARGET_OS GOARCH=$TARGET_ARCH) ..."
  GOOS=$TARGET_OS GOARCH=$TARGET_ARCH go build -o "$out" "$src"
  echo "  → $out"
}

# 无参数时显示用法
if [ $# -eq 0 ]; then
  echo "用法: ./build.sh [-windows] [-all] [-gateway] [-register] [-user] [-chat] [-group]"
  echo "  -windows   交叉编译为 Windows 可执行文件 (.exe)"
  echo "  -all       编译所有服务"
  echo "  -<服务名>  编译指定服务 (可指定多个)"
  exit 0
fi

TARGETS=()

for arg in "$@"; do
  case "$arg" in
    -windows)
      TARGET_OS="windows"
      EXT=".exe"
      ;;
    -all)
      TARGETS=(gateway register user chat group)
      ;;
    -gateway|-register|-user|-chat|-group)
      TARGETS+=("${arg#-}")
      ;;
    *)
      echo "未知参数: $arg"
      exit 1
      ;;
  esac
done

if [ ${#TARGETS[@]} -eq 0 ]; then
  echo "错误: 未指定构建目标"
  exit 1
fi

echo "=== 开始构建 NeauIM 服务 ==="
for name in "${TARGETS[@]}"; do
  build_service "$name"
done
echo "=== 构建完成 ==="
ls -lh "$OUTPUT_DIR/" 2>/dev/null
