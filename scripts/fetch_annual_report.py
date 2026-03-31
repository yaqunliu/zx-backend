#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
获取公司最新年报并转换为 Markdown
用法: python3 fetch_annual_report.py <股票代码>
输出: Markdown 内容（通过标准输出）
"""

import sys
import os
import json
import tempfile
from datetime import datetime
from urllib.parse import urlparse, parse_qs
from PyPDF2 import PdfReader

try:
    import akshare as ak
except ImportError:
    print("错误: 请先安装 akshare: pip3 install akshare", file=sys.stderr)
    sys.exit(1)

try:
    import requests
except ImportError:
    print("错误: 请先安装 requests: pip3 install requests", file=sys.stderr)
    sys.exit(1)


def normalize_date_format(date_str):
    """将日期字符串标准化为 YYYY-MM-DD 格式

    Args:
        date_str: 日期字符串，可能是 "2025-04-29" 或 "2025-04-29 00:00:00"

    Returns:
        格式化后的日期字符串 "YYYY-MM-DD"
    """
    try:
        # 尝试解析日期时间格式
        if ' ' in date_str:
            # 包含时间部分，如 "2025-04-29 00:00:00"
            dt = datetime.strptime(date_str, "%Y-%m-%d %H:%M:%S")
        else:
            # 只有日期部分，如 "2025-04-29"
            dt = datetime.strptime(date_str, "%Y-%m-%d")

        # 返回标准化的日期格式
        return dt.strftime("%Y-%m-%d")
    except Exception as e:
        # 如果解析失败，返回原始字符串
        print(f"警告: 日期格式化失败 ({date_str}): {str(e)}", file=sys.stderr)
        return date_str


def get_latest_annual_report_info(stock_code):
    """获取最新年报信息"""
    try:
        # 获取年报列表
        df = ak.stock_zh_a_disclosure_report_cninfo(
            symbol=stock_code,
            market="沪深京",
            category="年报",
            start_date="20200101",
            end_date=datetime.now().strftime("%Y%m%d")
        )

        if df is None or df.empty:
            return None

        # 按公告时间降序排列，获取最新的
        df = df.sort_values(by='公告时间', ascending=False)
        latest = df.iloc[0]

        # 解析 URL 获取 announcementId 和 announcementTime
        page_url = latest['公告链接']
        parsed_url = urlparse(page_url)
        params = parse_qs(parsed_url.query)

        announcement_id = params.get('announcementId', [None])[0]
        announcement_time = params.get('announcementTime', [None])[0]

        if not announcement_id or not announcement_time:
            raise Exception("无法从 URL 中提取公告 ID 或时间")

        # 标准化日期格式为 YYYY-MM-DD
        announcement_time = normalize_date_format(announcement_time)

        # 构造 PDF 直接下载链接
        # 格式: http://static.cninfo.com.cn/finalpage/YYYY-MM-DD/announcementId.PDF
        pdf_url = f"http://static.cninfo.com.cn/finalpage/{announcement_time}/{announcement_id}.PDF"

        return {
            'title': latest['公告标题'],
            'announcement_time': announcement_time,
            'pdf_url': pdf_url,
            'page_url': page_url
        }

    except Exception as e:
        print(f"获取年报信息失败: {str(e)}", file=sys.stderr)
        return None


def download_pdf(url, output_path):
    """下载 PDF 文件"""
    try:
        # 设置请求头，模拟浏览器访问
        headers = {
            'User-Agent': 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36'
        }

        # 发送 GET 请求，允许重定向
        response = requests.get(url, headers=headers, timeout=120, stream=True)

        # 检查响应状态
        if response.status_code != 200:
            raise Exception(f"HTTP 错误: 状态码 {response.status_code}")

        # 写入文件
        with open(output_path, 'wb') as f:
            for chunk in response.iter_content(chunk_size=8192):
                if chunk:  # 过滤掉保持连接的空块
                    f.write(chunk)

        # 检查文件是否成功下载
        if not os.path.exists(output_path) or os.path.getsize(output_path) == 0:
            raise Exception("文件下载失败或为空")

        return True

    except requests.exceptions.RequestException as e:
        raise Exception(f"下载 PDF 失败: {str(e)}")
    except Exception as e:
        raise Exception(f"下载 PDF 失败: {str(e)}")


def pdf_to_markdown(pdf_path, max_pages=50):
    """使用 PyPDF2 将 PDF 转换为 Markdown

    Args:
        pdf_path: PDF 文件路径
        max_pages: 最大处理页数（避免内容过长）

    Returns:
        Markdown 格式的文本
    """
    try:
        reader = PdfReader(pdf_path)
        total_pages = len(reader.pages)
        pages_to_process = min(total_pages, max_pages)

        markdown_content = []
        markdown_content.append(f"# 年报内容（前 {pages_to_process} 页 / 共 {total_pages} 页）\n\n")

        for page_num in range(pages_to_process):
            page = reader.pages[page_num]
            text = page.extract_text()
            if text.strip():
                markdown_content.append(f"## 第 {page_num + 1} 页\n\n")
                markdown_content.append(text)
                markdown_content.append("\n\n---\n\n")

        return ''.join(markdown_content)

    except Exception as e:
        raise Exception(f"PDF 转 Markdown 失败: {str(e)}")


def main():
    """主函数"""
    if len(sys.argv) < 2:
        print("用法: python3 fetch_annual_report.py <股票代码>", file=sys.stderr)
        sys.exit(1)

    stock_code = sys.argv[1]

    # 步骤 1: 获取最新年报信息（包含 PDF URL）
    report_info = get_latest_annual_report_info(stock_code)
    if not report_info:
        # 输出到 stdout 而不是 stderr，让 Go 可以解析
        print(json.dumps({"error": "未找到年报信息", "success": False}, ensure_ascii=False))
        sys.exit(0)

    pdf_url = report_info['pdf_url']

    # 步骤 2: 下载 PDF
    with tempfile.NamedTemporaryFile(suffix='.pdf', delete=False) as tmp_file:
        pdf_path = tmp_file.name

    try:
        download_pdf(pdf_url, pdf_path)

        # 步骤 3: 转换为 Markdown
        markdown_content = pdf_to_markdown(pdf_path, max_pages=50)

        # 步骤 4: 输出结果（JSON 格式）
        result = {
            "success": True,
            "title": report_info['title'],
            "announcement_time": report_info['announcement_time'],
            "markdown_content": markdown_content,
            "pdf_url": pdf_url,
            "page_url": report_info['page_url']
        }

        print(json.dumps(result, ensure_ascii=False))

    except Exception as e:
        # 输出到 stdout 而不是 stderr，让 Go 可以解析，并正常退出
        print(json.dumps({"error": str(e), "success": False}, ensure_ascii=False))
        sys.exit(0)

    finally:
        # 清理临时文件
        if os.path.exists(pdf_path):
            os.unlink(pdf_path)


if __name__ == '__main__':
    main()
