#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
获取公司指定年份的财务指标
用法: python3 fetch_financial_indicators.py <股票代码> <年份>
输出: JSON 格式的财务指标
"""

import sys
import json

try:
    import akshare as ak
except ImportError:
    print(json.dumps({"error": "请先安装 akshare: pip3 install akshare", "success": False}, ensure_ascii=False))
    sys.exit(1)


def get_financial_indicators(stock_code, year):
    """获取指定年份的财务指标"""
    try:
        # 添加市场前缀
        if stock_code.startswith('6'):
            stock_with_prefix = f'sh{stock_code}'
        else:
            stock_with_prefix = f'sz{stock_code}'

        # 获取利润表
        profit_df = ak.stock_financial_report_sina(stock=stock_with_prefix, symbol='利润表')
        # 获取资产负债表
        balance_df = ak.stock_financial_report_sina(stock=stock_with_prefix, symbol='资产负债表')

        if profit_df is None or profit_df.empty or balance_df is None or balance_df.empty:
            return None

        # 筛选指定年份的年报数据（12月31日）
        target_date = f'{year}1231'
        profit_year = profit_df[profit_df['报告日'] == target_date]
        balance_year = balance_df[balance_df['报告日'] == target_date]

        if profit_year.empty or balance_year.empty:
            return None

        # 获取本年数据
        current = profit_year.iloc[0]
        balance_current = balance_year.iloc[0]

        # 获取去年数据用于计算增长率
        prev_year = int(year) - 1
        prev_target_date = f'{prev_year}1231'
        profit_prev = profit_df[profit_df['报告日'] == prev_target_date]

        # 计算指标
        revenue = float(current['营业收入']) if current['营业收入'] else 0
        cost = float(current['营业成本']) if current['营业成本'] else 0
        net_profit = float(current['归属于母公司所有者的净利润']) if current['归属于母公司所有者的净利润'] else 0
        equity = float(balance_current['归属于母公司股东权益合计']) if balance_current['归属于母公司股东权益合计'] else 0

        # 计算毛利率
        gross_margin = ((revenue - cost) / revenue * 100) if revenue > 0 else None

        # 计算 ROE
        roe = (net_profit / equity * 100) if equity > 0 else None

        # 计算增长率
        revenue_growth = None
        profit_growth = None
        if not profit_prev.empty:
            prev = profit_prev.iloc[0]
            prev_revenue = float(prev['营业收入']) if prev['营业收入'] else 0
            prev_profit = float(prev['归属于母公司所有者的净利润']) if prev['归属于母公司所有者的净利润'] else 0

            if prev_revenue > 0:
                revenue_growth = ((revenue - prev_revenue) / prev_revenue * 100)
            if prev_profit > 0:
                profit_growth = ((net_profit - prev_profit) / prev_profit * 100)

        result = {
            "success": True,
            "stock_code": stock_code,
            "year": year,
            "date": target_date,
            "revenue_growth": round(revenue_growth, 2) if revenue_growth is not None else None,
            "net_profit_growth": round(profit_growth, 2) if profit_growth is not None else None,
            "gross_profit_margin": round(gross_margin, 2) if gross_margin is not None else None,
            "roe": round(roe, 2) if roe is not None else None
        }

        return result

    except Exception as e:
        return {"error": str(e), "success": False}


def main():
    """主函数"""
    if len(sys.argv) < 3:
        print(json.dumps({"error": "用法: python3 fetch_financial_indicators.py <股票代码> <年份>", "success": False}, ensure_ascii=False))
        sys.exit(1)

    stock_code = sys.argv[1]
    year = sys.argv[2]

    result = get_financial_indicators(stock_code, year)

    if result is None:
        print(json.dumps({"error": f"未找到 {year} 年的财务数据", "success": False}, ensure_ascii=False))
    else:
        print(json.dumps(result, ensure_ascii=False))


if __name__ == '__main__':
    main()
