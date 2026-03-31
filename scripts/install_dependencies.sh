#!/bin/bash
# 安装 Python 依赖脚本

set -e

echo "================================================"
echo "安装 Python 依赖"
echo "================================================"

# 检查 Python3 是否安装
if ! command -v python3 &> /dev/null; then
    echo "错误: 未找到 python3，请先安装 Python 3"
    exit 1
fi

# 检查 pip3 是否安装
if ! command -v pip3 &> /dev/null; then
    echo "错误: 未找到 pip3，请先安装 pip"
    exit 1
fi

echo "Python 版本: $(python3 --version)"
echo "pip 版本: $(pip3 --version)"
echo ""

# 安装依赖
echo "正在安装依赖包..."
pip3 install -r scripts/requirements.txt

echo ""
echo "================================================"
echo "✓ 依赖安装完成"
echo "================================================"

# 运行检查脚本验证
echo ""
python3 scripts/check_dependencies.py
