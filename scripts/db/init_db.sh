#!/bin/bash
#数据库表自动创建


# 获取脚本所在目录
SCRIPT_DIR=$(dirname "$(realpath "$0")")
SQL_FILE="$SCRIPT_DIR/create_tables.sql"

# 检查SQL文件是否存在
if [ ! -f "$SQL_FILE" ]; then
    echo "错误: SQL 文件 '$SQL_FILE' 不存在!"
    exit 1
fi

# 获取数据库连接参数
read -p "请输入数据库主机地址: " DB_HOST
read -p "请输入数据库端口 [3306]: " DB_PORT
DB_PORT=${DB_PORT:-3306}  # 默认值3306
read -p "请输入数据库用户名: " DB_USER
read -s -p "请输入数据库密码: " DB_PASSWORD
echo
read -p "请输入数据库名: " DB_NAME

# 执行SQL脚本
echo "正在执行SQL脚本..."
mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" $SSL_OPTS -D "$DB_NAME" < "$SQL_FILE"

# 检查执行状态
if [ $? -eq 0 ]; then
    echo "SQL 脚本执行成功!"
else
    echo "SQL 脚本执行失败!"
fi