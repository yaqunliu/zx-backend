#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
检查 Python 依赖是否已安装
返回 0 表示所有依赖都已安装，非 0 表示有依赖缺失
"""

import sys
import subprocess


def check_package(package_name):
    """检查单个包是否已安装"""
    try:
        __import__(package_name)
        return True
    except ImportError:
        return False


def main():
    """检查所有必需的依赖"""
    required_packages = {
        'akshare': 'akshare',
        'requests': 'requests',
        'PyPDF2': 'PyPDF2'
    }

    missing_packages = []

    print("检查 Python 依赖...")

    for import_name, package_name in required_packages.items():
        if check_package(import_name):
            print(f"✓ {package_name} 已安装")
        else:
            print(f"✗ {package_name} 未安装")
            missing_packages.append(package_name)

    if missing_packages:
        print(f"\n缺少以下依赖包: {', '.join(missing_packages)}")
        print(f"\n请运行以下命令安装:")
        print(f"  pip3 install -r scripts/requirements.txt")
        print(f"\n或单独安装:")
        print(f"  pip3 install {' '.join(missing_packages)}")
        sys.exit(1)
    else:
        print("\n✓ 所有依赖已安装")
        sys.exit(0)


if __name__ == '__main__':
    main()
