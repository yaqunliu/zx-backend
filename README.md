# ZX Backend 第三方 API 集成文档

## 概述

本文档详细说明了 ZX Backend 系统生成研报的流程及其集成的所有第三方 API 服务，包括 API 端点、认证方式以及使用场景。

---

## 目录

1. [Siray LLM API](#1-siray-llm-api)
2. [东方财富 API](#2-东方财富-api)
3. [腾讯云短信 API](#3-腾讯云短信-api)
4. [AKShare 数据接口](#4-akshare-数据接口)
5. [报告生成流程详解](#5-报告生成流程详解)
6. [环境变量配置](#6-环境变量配置)
7. [总结](#7-总结)

---

## 1. Siray LLM API

### 1.1 基本信息

- **服务提供商**: Siray AI
- **基础 URL**: `https://api.siray.ai/v1/`
- **文件位置**: `internal/llm/siray_client.go`, `internal/llm/siray_types.go`

### 1.2 API 端点

#### 1.2.1 Responses API
- **端点**: `https://api.siray.ai/v1/responses`
- **用途**: GPT-5.2 和 GPT-4o 模型调用
- **特性**: 支持推理能力（reasoning）、多轮对话

#### 1.2.2 Chat Completions API
- **端点**: `https://api.siray.ai/v1/chat/completions`
- **用途**: Google Gemini 模型调用
- **特性**: 标准 OpenAI 兼容格式

### 1.3 认证方式

```http
Authorization: Bearer {API_KEY}
Content-Type: application/json
```

- **认证类型**: Bearer Token
- **配置来源**: 环境变量 `SIRAY_API_KEY`

### 1.4 支持的模型

| 模型       | 模型 ID             | API 类型               | 用途                     |
|----------|-------------------|----------------------|------------------------|
| GPT-5.2  | `openai/gpt-5.2`  | Responses API        | 报告生成（主要模型）             |
| GPT-4o   | `openai/gpt-4o`   | Responses API        | 简单任务（问题分类、问题标题生成、问答任务） |
| Gemini   | `google/gemini-*` | Chat Completions API | 报告生成（备选模型）             |

### 1.5 超时和重试配置

- **超时时间**: 5 分钟（300 秒）
- **重试次数**: 3 次
- **重试策略**: 指数退避

---

## 2. 东方财富 API

### 2.1 基本信息

- **服务提供商**: 东方财富网（Eastmoney）
- **基础 URL**: `https://emweb.securities.eastmoney.com`
- **文件位置**: `pkg/utils/stock_api.go`
- **认证方式**: 无需认证（公开 API）

### 2.2 API 端点

#### 2.2.1 高管信息 API

**端点**: `https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax`

**请求方法**: GET

**请求参数**:
- `code`: 市场代码 + 股票代码（如 `SH600519`, `SZ000001`）

**市场代码规则**:
- `SH`: 上海证券交易所（股票代码以 6 开头）
- `SZ`: 深圳证券交易所（股票代码以 0 或 3 开头）

**请求示例**:
```
GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax?code=SH600519
```

**响应格式**:
```json
{
  "gglb": [
    {
      "PERSON_NAME": "丁雄军",
      "POSITION": "董事长",
      "POSITION_TYPE_CODE": "01",
      "AGE": "55",
      "SEX": "男",
      "HIGH_DEGREE": "硕士",
      "RESUME": "个人简历...",
      "SALARY": 1234567,
      "HOLD_NUM": 1000000,
      "INCUMBENT_TIME": "2023-01-01"
    }
  ]
}
```

**字段说明**:
- `PERSON_NAME`: 姓名
- `POSITION`: 职务
- `POSITION_TYPE_CODE`: 职位类型代码
- `AGE`: 年龄
- `SEX`: 性别
- `HIGH_DEGREE`: 最高学历
- `RESUME`: 个人简历
- `SALARY`: 年度薪酬（元，可能为 null）
- `HOLD_NUM`: 持股数量（股，可能为 null）
- `INCUMBENT_TIME`: 任职时间

**使用场景**:
- 核心摘要报告：获取高管团队信息
- 深度研究报告：获取高管背景
- 营销机会分析：识别高管层面的痛点

#### 2.2.2 公司基本信息 API

**端点**: `https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax`

**请求方法**: GET

**请求参数**:
- `code`: 市场代码 + 股票代码

**请求示例**:
```
GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code=SH600519
```

**响应格式**:
```json
{
  "jbzl": [
    {
      "SECU_CODE": "600519",
      "SECURITY_CODE": "600519",
      "SECURITY_NAME_ABBR": "贵州茅台",
      "ORG_NAME": "贵州茅台酒股份有限公司",
      "ORG_NAME_EN": "Kweichow Moutai Co., Ltd.",
      "FORMER_NAME": "贵州茅台",
      "SECURITY_TYPE": "A股",
      "TRADE_MARKET": "上交所",
      "INDUSTRY_CSRC1": "制造业",
      "LEGAL_PERSON": "丁雄军",
      "CHAIRMAN": "丁雄军",
      "SECRETARY": "王莉",
      "ORG_TEL": "0851-22386002",
      "ORG_EMAIL": "ir@moutai.com.cn",
      "ORG_WEB": "www.moutaichina.com",
      "ADDRESS": "贵州省仁怀市茅台镇",
      "REG_ADDRESS": "贵州省仁怀市茅台镇",
      "PROVINCE": "贵州",
      "REG_CAPITAL": 1256197.0,
      "EMP_NUM": 28000,
      "ORG_PROFILE": "公司简介...",
      "BUSINESS_SCOPE": "经营范围..."
    }
  ],
  "fxxg": [
    {
      "FOUND_DATE": "1999-11-20",
      "LISTING_DATE": "2001-08-27",
      "ISSUE_PRICE": 31.39,
      "TOTAL_ISSUE_NUM": 25000000,
      "NET_RAISE_FUNDS": 220000000
    }
  ]
}
```

**字段说明**:

**基本资料（jbzl）**:
- `SECU_CODE`: 证券代码
- `SECURITY_CODE`: 股票代码
- `SECURITY_NAME_ABBR`: 股票简称
- `ORG_NAME`: 公司全称
- `ORG_NAME_EN`: 公司英文名称
- `FORMER_NAME`: 曾用名
- `SECURITY_TYPE`: 证券类型
- `TRADE_MARKET`: 交易市场
- `INDUSTRY_CSRC1`: 证监会行业分类
- `LEGAL_PERSON`: 法人代表
- `CHAIRMAN`: 董事长
- `SECRETARY`: 董事会秘书
- `ORG_TEL`: 公司电话
- `ORG_EMAIL`: 公司邮箱
- `ORG_WEB`: 公司网址
- `ADDRESS`: 办公地址
- `REG_ADDRESS`: 注册地址
- `PROVINCE`: 所在省份
- `REG_CAPITAL`: 注册资本（万元）
- `EMP_NUM`: 员工人数
- `ORG_PROFILE`: 公司简介
- `BUSINESS_SCOPE`: 经营范围

**发行相关（fxxg）**:
- `FOUND_DATE`: 成立日期
- `LISTING_DATE`: 上市日期
- `ISSUE_PRICE`: 发行价格（元）
- `TOTAL_ISSUE_NUM`: 发行总量（股）
- `NET_RAISE_FUNDS`: 募集资金净额（万元）

**使用场景**:
- 深度研究报告：获取公司成立和上市时间
- 报告生成：获取公司基本信息

---

## 3. 腾讯云短信 API

### 3.1 基本信息

- **服务提供商**: 腾讯云（Tencent Cloud）
- **API 端点**: `https://sms.tencentcloudapi.com`
- **文件位置**: `pkg/utils/sms_api.go`
- **SDK**: 腾讯云 Go SDK

### 3.2 认证方式

使用腾讯云 SecretID 和 SecretKey 进行认证：

```go
credential := common.NewCredential(
    SecretID,   // 从环境变量读取
    SecretKey,  // 从环境变量读取
)
```

### 3.3 配置参数

| 参数 | 环境变量 | 说明 |
|------|----------|------|
| SecretID | `TENCENTCLOUD_SECRET_ID` | 腾讯云 API 密钥 ID |
| SecretKey | `TENCENTCLOUD_SECRET_KEY` | 腾讯云 API 密钥 Key |
| AppID | `SMS_APP_ID` | 短信应用 ID |
| SignName | `SMS_SIGN_NAME` | 短信签名 |
| TemplateID | `SMS_TEMPLATE_ID` | 短信模板 ID |
| Region | `SMS_REGION` | 服务区域（默认: ap-guangzhou） |

### 3.4 客户端配置

```go
cpf := profile.NewClientProfile()
cpf.HttpProfile.ReqMethod = "POST"
cpf.HttpProfile.ReqTimeout = 60  // 60 秒超时
cpf.HttpProfile.Endpoint = "sms.tencentcloudapi.com"
cpf.SignMethod = "HmacSHA1"
```

### 3.5 发送短信请求

**请求参数**:
```go
{
    "SmsSdkAppId": "1400000000",
    "SignName": "您的签名",
    "TemplateId": "000000",
    "TemplateParamSet": ["123456"],  // 模板参数（如验证码）
    "PhoneNumberSet": ["+8613711112222"]  // 手机号（需包含国际区号）
}
```

**参数说明**:
- `SmsSdkAppId`: 短信应用 ID
- `SignName`: 短信签名（需在腾讯云控制台申请）
- `TemplateId`: 短信模板 ID（需在腾讯云控制台申请）
- `TemplateParamSet`: 模板参数数组（如验证码、有效期等）
- `PhoneNumberSet`: 手机号数组（格式: +86 + 手机号）

**响应格式**:
```json
{
    "SendStatusSet": [
        {
            "SerialNo": "2024:1234567890",
            "PhoneNumber": "+8613711112222",
            "Fee": 1,
            "SessionContext": "",
            "Code": "Ok",
            "Message": "send success",
            "IsoCode": "CN"
        }
    ],
    "RequestId": "abc-123-def-456"
}
```

**字段说明**:
- `SerialNo`: 短信序列号
- `PhoneNumber`: 手机号
- `Fee`: 计费条数
- `Code`: 发送状态码（Ok 表示成功）
- `Message`: 状态描述
- `RequestId`: 请求 ID

### 3.6 使用场景

- **用户登录**: 发送短信验证码
- **验证码有效期**: 5 分钟
- **验证码存储**: Redis（key: `sms:code:{phone}`）

---

## 4. AKShare 数据接口

### 4.1 基本信息

- **数据源**: AKShare Python 库
- **文件位置**: `scripts/` 目录下的 Python 脚本
- **安装**: `pip install akshare`

### 4.2 年报数据接口

**脚本文件**: `scripts/fetch_annual_report.py`

**AKShare 函数**: `ak.stock_zh_a_disclosure_report_cninfo()`

**数据来源**: 巨潮资讯网（cninfo.com.cn）

**请求参数**:
```python
df = ak.stock_zh_a_disclosure_report_cninfo(
    symbol=stock_code,        # 股票代码（如 "600519"）
    market="沪深京",           # 市场范围
    category="年报",           # 报告类别
    start_date="20200101",    # 开始日期
    end_date="20240101"       # 结束日期
)
```

**返回字段**:
- `公告标题`: 年报标题（如"2023年年度报告"）
- `公告时间`: 发布时间
- `公告链接`: 页面链接（包含 announcementId 和 announcementTime）

**PDF 下载地址**:
```
http://static.cninfo.com.cn/finalpage/{YYYY-MM-DD}/{announcementId}.PDF
```

**示例**:
```
http://static.cninfo.com.cn/finalpage/2024-04-27/1220123456.PDF
```

**使用场景**:
- 核心摘要报告：获取最新年报内容
- 深度研究报告：分析公司年度经营情况
- 营销机会分析：识别公司痛点

**数据处理**:
1. 下载 PDF 文件
2. 使用 `marker` 工具转换为 Markdown
3. 提取文本内容供 LLM 分析

### 4.3 财务指标接口

**脚本文件**: `scripts/fetch_financial_indicators.py`

**AKShare 函数**: `ak.stock_financial_report_sina()`

**数据来源**: 新浪财经

**请求参数**:
```python
# 利润表
profit_df = ak.stock_financial_report_sina(
    stock="sh600519",  # 股票代码（需加市场前缀）
    symbol="利润表"
)

# 资产负债表
balance_df = ak.stock_financial_report_sina(
    stock="sh600519",
    symbol="资产负债表"
)
```

**市场前缀规则**:
- `sh`: 上海证券交易所（6 开头）
- `sz`: 深圳证券交易所（0 或 3 开头）

**计算指标**:

| 指标 | 计算公式 | 说明 |
|------|----------|------|
| 营业收入增长率 | (本期营业收入 - 上期营业收入) / 上期营业收入 × 100% | 衡量收入增长 |
| 净利润增长率 | (本期净利润 - 上期净利润) / 上期净利润 × 100% | 衡量盈利增长 |
| 毛利率 | (营业收入 - 营业成本) / 营业收入 × 100% | 衡量盈利能力 |
| 净资产收益率 | 净利润 / 净资产 × 100% | 衡量股东回报 |

**使用场景**:
- 核心摘要报告：展示公司财务表现
- 深度研究报告：分析财务健康状况

### 4.4 股票列表接口

**脚本文件**: `scripts/stock_init.py`

**AKShare 函数**:
- `ak.stock_info_a_code_name()`: 获取所有 A 股列表
- `ak.stock_individual_info_em()`: 获取个股详细信息

**数据来源**: 东方财富

**请求示例**:
```python
# 获取所有股票列表
df = ak.stock_info_a_code_name()

# 获取个股详情
detail_df = ak.stock_individual_info_em(symbol="600519")
```

**返回字段**:
- `code`: 股票代码
- `name`: 股票名称
- `industry`: 所属行业
- `market_cap`: 市值
- `pe_ratio`: 市盈率

**使用场景**:
- 系统初始化：加载所有股票数据到 Redis
- 股票搜索：提供模糊搜索功能

### 4.5 请求限制和重试策略

**限流策略**:
```python
# 每次请求后随机延迟 0.5-1.5 秒
time.sleep(random.uniform(0.5, 1.5))

# 每 50 个请求后额外延迟 3-5 秒
if idx % 50 == 0:
    time.sleep(random.uniform(3, 5))
```

**重试机制**:
```python
max_retries = 3  # 最多重试 3 次

# 指数退避策略
wait_time = (2 ** retry_count) + random.uniform(0, 1)
```

**错误处理**:
- 网络超时：自动重试
- 数据缺失：记录日志，继续处理
- API 限流：增加延迟后重试

---

## 5. 报告生成流程详解

本章节详细说明三种报告类型的完整生成流程，包括每个阶段调用的第三方 API、数据处理方式以及阶段间的数据流转。

### 5.1 核心摘要报告生成流程（3 阶段）

#### 流程概览

```
用户请求 → 创建任务 → Stage 1 → Stage 2 → Stage 3 → 报告完成
```

#### Stage 1: 生成公司基本面

**执行时间**: 约 2-3 分钟

**第三方 API 调用顺序**:

1. **调用 Python 脚本获取年报**
   ```bash
   python scripts/fetch_annual_report.py --stock_code 600519
   ```
    - 使用 AKShare 的 `ak.stock_zh_a_disclosure_report_cninfo()` 函数
    - 从巨潮资讯网获取最新年报 PDF
    - 下载地址: `http://static.cninfo.com.cn/finalpage/{date}/{id}.PDF`
    - 使用 `marker` 工具将 PDF 转换为 Markdown
    - **输出**: 年报 Markdown 文本

2. **调用 Siray LLM API 生成公司信息**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 公司基本面 JSON 数据（公司概况、财务表现、关键指标）

3. **调用 Python 脚本获取财务指标**
   ```bash
   python scripts/fetch_financial_indicators.py --stock_code 600519
   ```
    - 使用 AKShare 的 `ak.stock_financial_report_sina()` 函数
    - 从新浪财经获取利润表和资产负债表
    - 计算营业收入增长率、净利润增长率、毛利率、ROE
    - **输出**: 财务指标 JSON 数据

4. **调用东方财富 API 获取高管信息**
    - **端点**: `GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax?code=SH600519`
    - **响应**: 高管列表（姓名、职务、年龄、学历、简历、薪酬、持股）
    - **输出**: 高管信息数组

5. **保存到数据库**
    - 将 CompanyData（公司基本面）保存到 `zx_report_core_summary` 表
    - 将 Executives（高管信息）保存到 `other_data` 字段
    - 更新 `zx_generation_stage` 表，标记 Stage 1 完成
    - 更新 `zx_history_record` 表，进度更新为 33%

6. **触发下一阶段**
    - 将 Stage 2 任务加入 Redis 队列（Asynq）
    - 任务类型: `core_summary:stage2`

#### Stage 2: 生成行业基本面

**执行时间**: 约 1-2 分钟

**第三方 API 调用顺序**:

1. **从数据库读取 Stage 1 结果**
    - 读取 CompanyData（公司基本面信息）
    - 提取公司所属行业、业务范围等信息

2. **调用 Siray LLM API 生成行业分析**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 行业基本面 JSON 数据（宏观趋势、市场规模、产业链、市场份额）

3. **保存到数据库**
    - 将 IndustryData（行业基本面）保存到 `zx_report_core_summary` 表
    - 更新 `zx_generation_stage` 表，标记 Stage 2 完成
    - 更新 `zx_history_record` 表，进度更新为 66%

4. **触发下一阶段**
    - 将 Stage 3 任务加入 Redis 队列
    - 任务类型: `core_summary:stage3`

#### Stage 3: 生成投资逻辑

**执行时间**: 约 1-2 分钟

**第三方 API 调用顺序**:

1. **从数据库读取前两阶段结果**
    - 读取 CompanyData（Stage 1）
    - 读取 IndustryData（Stage 2）

2. **调用 Siray LLM API 生成投资逻辑**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 投资逻辑 JSON 数据（投资论点、核心亮点）

3. **保存到数据库并标记完成**
    - 将 InvestmentLogic 和 CoreFeatures 保存到 `zx_report_core_summary` 表
    - 更新 `zx_generation_stage` 表，标记 Stage 3 完成
    - 更新 `zx_history_record` 表：
        - 状态改为 `completed`
        - 进度更新为 100%
        - 记录完成时间

**总耗时**: 约 4-7 分钟

---

### 5.2 深度研究报告生成流程（5 阶段）

#### 流程概览

```
用户请求 → 创建任务 → Stage 1 → Stage 2 → Stage 3 → Stage 4 → Stage 5 → 报告完成
```

#### Stage 1: 收集基础信息

**执行时间**: 约 30 秒

**第三方 API 调用顺序**:

1. **调用东方财富 API 获取高管信息**
    - **端点**: `GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax?code=SH600519`
    - **输出**: 高管列表

2. **保存到数据库**
    - 将 BasicInfo（股票名称 + 高管信息）保存到 `zx_report_deep_research` 表
    - 更新进度为 20%

3. **触发下一阶段**
    - 将 Stage 2 任务加入队列

**注意**: 此阶段不调用 LLM，仅收集基础数据

#### Stage 2: 生成行业分析

**执行时间**: 约 1-2 分钟

**第三方 API 调用顺序**:

1. **调用 Siray LLM API 生成深度行业分析**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 深度行业分析 JSON（行业概况、市场趋势、竞争格局、增长驱动因素）

2. **保存到数据库**
    - 将 IndustryAnalysis 保存到 `zx_report_deep_research` 表
    - 更新进度为 40%

3. **触发下一阶段**
    - 将 Stage 3 任务加入队列

#### Stage 3: 生成公司分析

**执行时间**: 约 2-3 分钟

**第三方 API 调用顺序**:

1. **从数据库读取前两阶段结果**
    - 读取 BasicInfo（Stage 1）
    - 读取 IndustryAnalysis（Stage 2）

2. **调用 Python 脚本获取年报**
   ```bash
   python scripts/fetch_annual_report.py --stock_code 600519
   ```
    - 使用 AKShare 从巨潮资讯网获取年报 PDF
    - 转换为 Markdown 格式
    - **输出**: 年报文本 + PDF URL

3. **调用 Siray LLM API 生成公司分析**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 深度公司分析 JSON（公司概况、商业模式、财务分析、竞争优势）

4. **调用东方财富 API 获取公司信息**
    - **端点**: `GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code=SH600519`
    - **提取**: 成立日期、上市日期
    - **输出**: 公司基本信息

5. **保存到数据库**
    - 将 CompanyAnalysis 保存到 `zx_report_deep_research` 表
    - 将年报引用（标题 + PDF URL）保存到 `references` 字段
    - 更新进度为 60%

6. **触发下一阶段**
    - 将 Stage 4 任务加入队列

#### Stage 4: 生成投资建议

**执行时间**: 约 1-2 分钟

**第三方 API 调用顺序**:

1. **从数据库读取前三阶段结果**
    - 读取 IndustryAnalysis（Stage 2）
    - 读取 CompanyAnalysis（Stage 3）

2. **调用 Siray LLM API 生成投资建议**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 投资建议 JSON（投资评级、目标价、风险因素、投资建议）

3. **保存到数据库**
    - 将 InvestmentAdvice 保存到 `zx_report_deep_research` 表
    - 更新进度为 80%

4. **触发下一阶段**
    - 将 Stage 5 任务加入队列

#### Stage 5: 生成摘要

**执行时间**: 约 1-2 分钟

**第三方 API 调用顺序**:

1. **从数据库读取前四阶段结果**
    - 读取 IndustryAnalysis（Stage 2）
    - 读取 CompanyAnalysis（Stage 3）
    - 读取 InvestmentAdvice（Stage 4）

2. **调用 Siray LLM API 生成报告摘要**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 报告摘要 JSON（执行摘要、关键发现、核心亮点）

3. **保存到数据库并标记完成**
    - 将 Summary 保存到 `zx_report_deep_research` 表
    - 更新状态为 `completed`
    - 更新进度为 100%
    - 记录完成时间

**总耗时**: 约 6-10 分钟

---

### 5.3 营销机会分析生成流程（3 阶段）

#### 流程概览

```
用户请求 → 创建任务 → Stage 1 → Stage 2 → Stage 3 → 分析完成
```

#### Stage 1: 识别痛点

**执行时间**: 约 2-3 分钟

**第三方 API 调用顺序**:

1. **调用东方财富 API 获取高管信息**
    - **端点**: `GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanyManagement/PageAjax?code=SH600519`
    - **输出**: 高管列表（用于识别高管层面痛点）

2. **从数据库加载痛点库**
    - 查询 `zx_pain_point` 表
    - 获取所有痛点类别和描述（不包含解决方案）
    - **输出**: 痛点库列表

3. **（可选）调用 Python 脚本获取年报摘要**
   ```bash
   python scripts/fetch_annual_report.py --stock_code 600519 --summary_only
   ```
    - 获取年报关键信息摘要
    - **输出**: 年报摘要文本

4. **调用 Siray LLM API 识别痛点**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 识别的痛点 JSON（公司层面痛点 + 高管层面痛点 + 识别理由）

5. **保存到数据库**
    - 将 IdentifiedPainPoints 保存到 `zx_marketing_opportunity_analysis` 表
    - 更新进度为 33%

6. **触发下一阶段**
    - 将 Stage 2 任务加入队列

#### Stage 2: 匹配痛点库

**执行时间**: 约 2-3 分钟

**第三方 API 调用顺序**:

1. **从数据库读取 Stage 1 结果**
    - 读取 IdentifiedPainPoints（识别的痛点）

2. **从数据库加载痛点库（不含解决方案）**
    - 查询 `zx_pain_point` 表
    - 获取痛点 ID、类别、描述（不包含解决方案）
    - **输出**: 痛点库列表

3. **调用 Siray LLM API 进行痛点匹配**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 匹配结果 JSON（Top 10 匹配痛点 + 置信度分数 + 匹配理由）

4. **保存到数据库**
    - 将 MatchedPainPoints（Top 10）保存到 `zx_marketing_opportunity_analysis` 表
    - 更新进度为 66%

5. **触发下一阶段**
    - 将 Stage 3 任务加入队列

#### Stage 3: 生成营销报告

**执行时间**: 约 2-3 分钟

**第三方 API 调用顺序**:

1. **从数据库读取前两阶段结果**
    - 读取 IdentifiedPainPoints（Stage 1）
    - 读取 MatchedPainPoints（Stage 2）

2. **从数据库加载完整痛点数据（含解决方案）**
    - 查询 `zx_pain_point` 表
    - 获取 Top 10 匹配痛点的完整信息（包含解决方案）
    - **输出**: 完整痛点数据（痛点 + 解决方案 + 预期效果）

3. **（可选）调用 Python 脚本获取年报摘要**
   ```bash
   python scripts/fetch_annual_report.py --stock_code 600519 --summary_only
   ```
    - **输出**: 年报摘要文本

4. **调用 Siray LLM API 生成营销机会报告**
    - **端点**: `POST https://api.siray.ai/v1/responses`
    - **模型**: `openai/gpt-5.2` 或 `google/gemini-3-pro-preview`
    - **输出**: 营销机会报告 JSON（公司画像 + 公司层面机会 + 高管层面机会 + 营销策略摘要）

5. **调用东方财富 API 获取公司名称**
    - **端点**: `GET https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code=SH600519`
    - **提取**: 公司全称
    - **输出**: 公司名称

6. **保存到数据库并标记完成**
    - 将完整营销分析保存到 `zx_marketing_opportunity_analysis` 表
    - 更新状态为 `completed`
    - 更新进度为 100%
    - 记录完成时间

**总耗时**: 约 6-9 分钟

---

### 5.4 数据流转图

#### 核心摘要报告数据流

```
Python (AKShare) → 年报 PDF → Markdown
                                    ↓
东方财富 API → 高管信息 ────────────→ Stage 1
                                    ↓
新浪财经 (AKShare) → 财务指标 ──→ Siray LLM → 公司基本面
                                    ↓
                              保存到数据库
                                    ↓
                              读取公司基本面
                                    ↓
                              Stage 2 → Siray LLM → 行业基本面
                                    ↓
                              保存到数据库
                                    ↓
                              读取公司 + 行业数据
                                    ↓
                              Stage 3 → Siray LLM → 投资逻辑
                                    ↓
                              报告完成
```

#### 深度研究报告数据流

```
东方财富 API → 高管信息 → Stage 1 → 保存基础信息
                                    ↓
                              Stage 2 → Siray LLM → 行业分析
                                    ↓
                              保存到数据库
                                    ↓
Python (AKShare) → 年报 PDF ────→ Stage 3
                                    ↓
东方财富 API → 公司信息 ─────────→ Siray LLM → 公司分析
                                    ↓
                              保存到数据库
                                    ↓
                              Stage 4 → Siray LLM → 投资建议
                                    ↓
                              保存到数据库
                                    ↓
                              Stage 5 → Siray LLM → 报告摘要
                                    ↓
                              报告完成
```

#### 营销机会分析数据流

```
东方财富 API → 高管信息 ────────→ Stage 1
                                    ↓
MySQL → 痛点库（不含方案）──────→ Siray LLM → 识别痛点
                                    ↓
Python (可选) → 年报摘要 ────────┘
                                    ↓
                              保存到数据库
                                    ↓
                              读取识别的痛点
                                    ↓
MySQL → 痛点库（不含方案）──────→ Stage 2 → Siray LLM → 匹配痛点
                                    ↓
                              保存 Top 10 匹配
                                    ↓
                              读取匹配结果
                                    ↓
MySQL → 完整痛点数据（含方案）──→ Stage 3
                                    ↓
东方财富 API → 公司名称 ─────────→ Siray LLM → 营销报告
                                    ↓
                              分析完成
```

---

### 5.5 错误处理和重试机制

#### 第三方 API 调用失败处理

1. **Siray LLM API 超时**
    - 超时时间: 5 分钟
    - 重试次数: 3 次
    - 重试策略: 指数退避（2^n 秒）
    - 失败后: 标记任务失败，记录错误信息

2. **东方财富 API 失败**
    - 超时时间: 30 秒
    - 重试次数: 3 次
    - 失败后: 使用默认值或跳过该数据项

3. **Python 脚本执行失败**
    - 年报获取失败: 继续执行，不使用年报数据
    - 财务指标获取失败: 使用空值，继续执行

4. **数据库操作失败**
    - 使用事务保证数据一致性
    - 失败后回滚，重试整个阶段

#### 任务恢复机制

系统每 5 分钟运行一次任务恢复服务：

1. **检测卡住的任务**
    - 状态为 `processing` 且超过 10 分钟未更新
    - 自动重置为 `pending` 状态

2. **重试失败的任务**
    - 状态为 `failed` 且重试次数 < 3
    - 重新加入队列执行

---

## 6. 环境变量配置

### 6.1 LLM 配置

```bash
# Siray API 配置
SIRAY_API_KEY=your_siray_api_key_here
SIRAY_MODEL_ID=openai/gpt-5.2
```

### 6.2 短信配置

```bash
# 腾讯云短信配置
TENCENTCLOUD_SECRET_ID=your_secret_id_here
TENCENTCLOUD_SECRET_KEY=your_secret_key_here
SMS_APP_ID=1400000000
SMS_SIGN_NAME=您的签名
SMS_TEMPLATE_ID=000000
SMS_REGION=ap-guangzhou
```

### 6.3 配置文件位置

- **示例文件**: `.env.example`
- **实际配置**: `.env`（不提交到版本控制）

---

## 7. 总结

### 7.1 API 集成概览

| API 服务 | 用途 | 认证方式 | 调用方式 | 超时时间 |
|---------|------|---------|---------|---------|
| Siray LLM | AI 报告生成、智能问答 | Bearer Token | Go HTTP Client | 5 分钟 |
| 东方财富 | 高管信息、公司基本信息 | 无需认证 | Go HTTP Client | 30 秒 |
| 腾讯云短信 | 验证码发送 | SecretID/Key | 腾讯云 SDK | 60 秒 |
| 巨潮资讯网 | 年报 PDF 下载 | 无需认证 | Python + AKShare | - |
| 新浪财经 | 财务指标数据 | 无需认证 | Python + AKShare | - |
| 东方财富（AKShare） | 股票列表和详情 | 无需认证 | Python + AKShare | - |

### 7.2 数据流向

#### 报告生成流程
```
东方财富 API → 公司/高管信息
     ↓
新浪财经 API → 财务指标
     ↓
巨潮资讯网 → 年报 PDF
     ↓
Siray LLM → 分析生成报告
```

#### 用户认证流程
```
腾讯云短信 API → 发送验证码
     ↓
用户输入验证码 → 验证通过
     ↓
JWT Token → 用户会话管理
```

#### 数据初始化流程
```
AKShare → 获取全量股票数据
     ↓
Redis 缓存 → 提供快速查询
```

### 7.3 错误处理机制

所有第三方 API 集成都实现了以下错误处理机制：

1. **超时控制**: 每个 API 调用都设置了合理的超时时间
2. **重试机制**: 失败后自动重试（最多 3 次）
3. **指数退避**: 重试间隔逐渐增加，避免频繁请求
4. **错误日志**: 详细记录错误信息，便于排查问题
5. **降级策略**: 关键数据缺失时，系统仍能继续运行

### 7.4 性能优化

1. **缓存策略**: 股票数据缓存在 Redis 中，减少 API 调用
2. **并发控制**: 使用 Goroutine 并发处理多个任务
3. **限流保护**: Python 脚本实现了请求限流，避免 IP 封禁
4. **异步处理**: 报告生成采用异步任务队列，提高响应速度

### 7.5 安全性考虑

1. **API 密钥管理**: 所有密钥存储在环境变量中，不提交到代码库
2. **HTTPS 加密**: 所有 API 调用使用 HTTPS 协议
3. **请求验证**: 对外部 API 返回的数据进行验证和清洗
4. **错误信息脱敏**: 日志中不记录敏感信息（如 API 密钥）

---

## 附录

### A. 相关文件位置

**Go 代码**:
- `internal/llm/siray_client.go` - Siray LLM 客户端
- `internal/llm/siray_types.go` - Siray API 类型定义
- `pkg/utils/stock_api.go` - 东方财富 API 客户端
- `pkg/utils/sms_api.go` - 腾讯云短信客户端

**Python 脚本**:
- `scripts/fetch_annual_report.py` - 年报获取脚本
- `scripts/fetch_financial_indicators.py` - 财务指标获取脚本
- `scripts/stock_init.py` - 股票数据初始化脚本

**配置文件**:
- `.env.example` - 环境变量示例
- `config/config.go` - 配置加载逻辑

### B. 依赖安装

**Go 依赖**:
```bash
go mod download
```

**Python 依赖**:
```bash
pip install -r scripts/requirements.txt
```

主要 Python 包：
- `akshare`: 金融数据接口
- `pandas`: 数据处理
- `requests`: HTTP 请求

---

**文档版本**: 1.0
**最后更新**: 2026-02-05
