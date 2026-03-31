#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
股票数据初始化脚本 - 获取全量股票数据并标准化
"""

import sys
import json
import re
import time
import random
import akshare as ak


def normalize_name(name):
    """标准化股票名称：去除所有空格"""
    return re.sub(r'\s+', '', name).lower()


def get_all_stocks_with_detail():
    """获取所有A股股票的详细信息"""
    try:
        # 1. 获取所有股票列表
        print("正在获取股票列表...", file=sys.stderr)
        df = ak.stock_info_a_code_name()
        total = len(df)
        print(f"共找到 {total} 只股票", file=sys.stderr)

        # 2. 获取每只股票的详细信息
        all_stocks = []

        for idx, (_, row) in enumerate(df.iterrows(), 1):
            code = row['code']

            # 打印进度
            if idx % 100 == 0 or idx == total:
                print(f"进度: {idx}/{total} ({idx*100//total}%)", file=sys.stderr)

            # 添加随机延迟避免IP封禁 (0.5-1.5秒)
            time.sleep(random.uniform(0.5, 1.5))

            # 每50个请求后增加额外延迟
            if idx % 50 == 0:
                extra_delay = random.uniform(3, 5)
                print(f"休息 {extra_delay:.1f} 秒以避免封禁...", file=sys.stderr)
                time.sleep(extra_delay)

            # 重试机制：最多重试3次
            max_retries = 3
            retry_count = 0
            success = False

            while retry_count < max_retries and not success:
                try:
                    # 获取详细信息
                    detail_df = ak.stock_individual_info_em(symbol=code)
                    detail = detail_df.to_dict('records')

                    all_stocks.append({
                        'code': code,
                        'detail': detail
                    })
                    success = True
                except Exception as e:
                    retry_count += 1
                    if retry_count < max_retries:
                        # 指数退避：等待时间随重试次数增加
                        wait_time = (2 ** retry_count) + random.uniform(0, 1)
                        print(f"获取 {code} 失败，{wait_time:.1f}秒后重试 ({retry_count}/{max_retries})...", file=sys.stderr)
                        time.sleep(wait_time)
                    else:
                        # 最终失败，只保存基础信息
                        print(f"获取 {code} 最终失败: {str(e)}", file=sys.stderr)
                        all_stocks.append({
                            'code': code,
                            'detail': []
                        })

        print(json.dumps({'data': all_stocks}, ensure_ascii=False))

    except Exception as e:
        print(json.dumps({'error': str(e)}), file=sys.stderr)
        sys.exit(1)


if __name__ == '__main__':
    get_all_stocks_with_detail()
