#!/bin/bash

echo "=== MySQL 诊断工具 ==="
echo

echo "1. 检查 MySQL 是否已安装:"
if command -v mysql &> /dev/null; then
    echo "✓ MySQL 客户端已安装"
    mysql --version
else
    echo "✗ MySQL 客户端未找到"
fi
echo

echo "2. 检查 MySQL 服务状态:"
if brew list | grep -q mysql; then
    echo "✓ 通过 Homebrew 安装的 MySQL"
    brew services list | grep mysql
else
    echo "✗ 未通过 Homebrew 安装 MySQL"
fi
echo

echo "3. 检查进程:"
ps aux | grep -i mysql | grep -v grep
echo

echo "4. 检查 socket 文件:"
SOCKETS=("/tmp/mysql.sock" "/var/lib/mysql/mysql.sock" "/usr/local/mysql/data/mysql.sock")
for sock in "${SOCKETS[@]}"; do
    if [ -S "$sock" ]; then
        echo "✓ 找到 socket: $sock"
    else
        echo "✗ 未找到: $sock"
    fi
done
echo

echo "5. 检查 MySQL 配置文件:"
CONFIGS=("/etc/my.cnf" "/etc/mysql/my.cnf" "/usr/local/etc/my.cnf" "~/.my.cnf")
for config in "${CONFIGS[@]}"; do
    expanded=$(eval echo "$config")
    if [ -f "$expanded" ]; then
        echo "✓ 配置文件: $expanded"
        echo "  内容预览:"
        grep -E "^(socket|port|bind-address)" "$expanded" 2>/dev/null || echo "  (无法读取配置)"
    fi
done
echo

echo "=== 建议的解决方案 ==="
echo "1. 启动 MySQL 服务:"
echo "   brew services start mysql"
echo "   或者: sudo /usr/local/mysql/support-files/mysql.server start"
echo
echo "2. 如果仍未解决，重新安装 MySQL:"
echo "   brew uninstall mysql"
echo "   brew install mysql"
echo "   brew services start mysql"
echo
echo "3. 使用 TCP 连接测试:"
echo "   mysql -u root -p -h 127.0.0.1"