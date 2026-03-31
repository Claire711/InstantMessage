#!/bin/bash
# NeauIM 测试环境一键部署脚本

set -e  # 遇到错误立即退出

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 打印带颜色的信息
info() {
    echo -e "${GREEN}[INFO] $1${NC}"
}

warn() {
    echo -e "${YELLOW}[WARN] $1${NC}"
}

error() {
    echo -e "${RED}[ERROR] $1${NC}"
}

# 保存当前分支名
CURRENT_BRANCH=$(git rev-parse --abbrev-ref HEAD)
info "当前分支: $CURRENT_BRANCH"

# 确保工作区干净
if [[ -n $(git status -s) ]]; then
    error "工作区有未提交的更改，请先提交或暂存更改"
    git status
    exit 1
fi

# 拉取最新代码
info "拉取最新代码..."
git fetch origin

# 检查 test 分支是否存在
if git show-ref --verify --quiet refs/heads/test; then
    info "test 分支已存在，切换并更新..."
    git checkout test
    git pull origin test
else
    info "创建 test 分支..."
    git checkout -b test
fi

# 合并当前分支到 test
if [[ "$CURRENT_BRANCH" != "test" ]]; then
    info "合并 $CURRENT_BRANCH 到 test 分支..."
    git merge $CURRENT_BRANCH -m "合并 $CURRENT_BRANCH 到 test 分支"
fi

# 推送到远程仓库
info "推送 test 分支到远程仓库..."
git push origin test

# 连接到服务器并部署
info "开始部署到测试服务器..."

# 替换为您的服务器信息
SERVER_IP="14.103.224.95"
SERVER_USER="root"
DEPLOY_PATH="neauim/backend"

# 远程部署命令
ssh $SERVER_USER@$SERVER_IP << EOF
    export PATH=\$PATH:/usr/local/go/bin:/root/go/bin
    set -e
    #清空部署目录 排除.git目录
    # 进入目录
    cd "$DEPLOY_PATH"

    # 遍历所有文件和目录
    for item in *; do
        if [[ "$item" != ".git" ]]; then
            rm -rf "$item"
         fi
    done

    git fetch origin
    git checkout test
    git pull origin test
    git reset --hard origin/test
    make proto
    go build -o neauim cmd/main.go
    # 如果有正在运行的服务，需要先停止
    pkill -f neauim || true
    # 启动服务，并将日志输出到文件
    nohup ./neauim > neauim.log 2>&1 &
    echo "部署完成，服务已重启"
EOF

if [[ $? -ne 0 ]]; then
    error "远程部署失败"
    exit 1
fi

info "部署流程完成！"
git checkout $CURRENT_BRANCH
info "已切回 $CURRENT_BRANCH 分支"