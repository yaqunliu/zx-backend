# Scripts 目录说明

本目录包含项目使用的 Python 脚本和依赖管理工具。

## Python 依赖

项目中的 Python 脚本需要以下依赖包：

- `akshare` - 用于获取股票数据
- `requests` - 用于 HTTP 请求
- `PyPDF2` - 用于 PDF 文件处理

## 安装依赖

### 方式一：使用安装脚本（推荐）

```bash
./scripts/install_dependencies.sh
```

### 方式二：使用 pip 直接安装

```bash
pip3 install -r scripts/requirements.txt
```

### 方式三：单独安装

```bash
pip3 install akshare requests PyPDF2
```

## 检查依赖

检查依赖是否已正确安装：

```bash
python3 scripts/check_dependencies.py
```

## 脚本说明

### stock_init.py
获取全量 A 股股票数据并标准化。

用法：
```bash
python3 scripts/stock_init.py
```

### fetch_annual_report.py
获取指定股票的最新年报并转换为 Markdown 格式。

用法：
```bash
python3 scripts/fetch_annual_report.py <股票代码>
```

示例：
```bash
python3 scripts/fetch_annual_report.py 688158
```

### check_dependencies.py
检查 Python 依赖是否已安装。

用法：
```bash
python3 scripts/check_dependencies.py
```

## 部署注意事项

在部署应用前，请确保：

1. 已安装 Python 3
2. 已安装所有 Python 依赖
3. 运行 `python3 scripts/check_dependencies.py` 确认依赖安装正确

应用启动时会自动检查 Python 依赖，如果缺少依赖会提示安装命令。
