package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	// Redis key 前缀
	stockDetailPrefix    = "stock:detail:"    // stock:detail:{code}
	stockNormalizedIndex = "stock:name:index" // Hash: normalized_name -> code
)

// StockService 股票服务接口
type StockService interface {
	SearchStock(c *gin.Context, query string) ([]*model.Stock, error)
	InitStockCache(ctx context.Context) error
}

type stockService struct {
	redis          *redis.Client
	initScriptPath string
}

// NewStockService 创建股票服务
func NewStockService(redis *redis.Client) StockService {
	return &stockService{
		redis:          redis,
		initScriptPath: "scripts/stock_init.py",
	}
}

// getPythonCommand 获取可用的 Python 命令
func (s *stockService) getPythonCommand() string {
	if err := exec.Command("which", "python3").Run(); err == nil {
		return "python3"
	}
	return "python"
}

// isStockCode 判断是否为股票代码格式
func (s *stockService) isStockCode(query string) bool {
	pattern1 := `^\d{6}$`
	pattern2 := `^(SH|SZ|sh|sz)\d{6}$`

	matched1, _ := regexp.MatchString(pattern1, query)
	matched2, _ := regexp.MatchString(pattern2, query)

	return matched1 || matched2
}

// getMarketType 根据股票代码推断市场类型
func (s *stockService) getMarketType(code string) string {
	if strings.HasPrefix(code, "688") {
		return "科创板"
	} else if strings.HasPrefix(code, "300") || strings.HasPrefix(code, "301") {
		return "创业板"
	} else if strings.HasPrefix(code, "60") {
		return "上交所主板"
	} else if strings.HasPrefix(code, "00") || strings.HasPrefix(code, "001") {
		return "深交所主板"
	}
	return "其他"
}

// parseStockDetail 解析 Python 返回的股票详细信息
func (s *stockService) parseStockDetail(code string, detail []map[string]interface{}) *model.Stock {
	stock := &model.Stock{
		Code:       code,
		MarketType: s.getMarketType(code),
	}

	// 解析详细信息
	for _, item := range detail {
		itemName, _ := item["item"].(string)
		value := item["value"]

		switch itemName {
		case "股票简称":
			if v, ok := value.(string); ok {
				stock.Name = v
			}
		case "行业":
			if v, ok := value.(string); ok {
				stock.Industry = v
			}
		case "上市时间":
			if v, ok := value.(float64); ok {
				stock.ListDate = strconv.Itoa(int(v))
			}
		case "总股本":
			if v, ok := value.(float64); ok {
				stock.TotalShares = v
			}
		case "流通股":
			if v, ok := value.(float64); ok {
				stock.FloatShares = v
			}
		}
	}

	return stock
}

// normalizeName 标准化股票名称（去除所有空格并转小写）
func (s *stockService) normalizeName(name string) string {
	// 去除所有空格
	name = strings.ReplaceAll(name, " ", "")
	name = strings.ReplaceAll(name, "\t", "")
	// 转小写
	return strings.ToLower(name)
}

// InitStockCache 初始化股票缓存到 Redis
func (s *stockService) InitStockCache(ctx context.Context) error {
	logger.Info("Initializing stock cache from AKShare...")
	startTime := time.Now()

	// 调用 Python 脚本获取全量数据
	pythonCmd := s.getPythonCommand()
	cmd := exec.Command(pythonCmd, s.initScriptPath)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		logger.Error("Failed to execute stock init script",
			zap.Error(err),
			zap.String("stderr", stderr.String()))
		return fmt.Errorf("failed to execute stock init script: %w", err)
	}

	// 解析返回数据
	var result struct {
		Data []struct {
			Code   string                   `json:"code"`
			Detail []map[string]interface{} `json:"detail"`
		} `json:"data"`
		Error string `json:"error"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return fmt.Errorf("failed to parse stock data: %w", err)
	}

	if result.Error != "" {
		return fmt.Errorf("python script error: %s", result.Error)
	}

	logger.Info("Parsing stock data and caching to Redis...",
		zap.Int("total_stocks", len(result.Data)))

	// 使用 Pipeline 批量写入 Redis
	pipe := s.redis.Pipeline()
	batchSize := 100
	count := 0

	for _, item := range result.Data {
		// 未获取到股票详情，则不写入
		if len(item.Detail) == 0 {
			continue
		}

		// 解析股票详细信息
		stock := s.parseStockDetail(item.Code, item.Detail)

		// 序列化股票数据
		stockJSON, err := json.Marshal(stock)
		if err != nil {
			logger.Error("Failed to marshal stock", zap.String("code", item.Code), zap.Error(err))
			continue
		}

		// 1. 存储股票详细信息
		detailKey := stockDetailPrefix + item.Code
		pipe.Set(ctx, detailKey, stockJSON, 0)

		// 2. 建立标准化名称索引
		normalizedName := s.normalizeName(stock.Name)
		pipe.HSet(ctx, stockNormalizedIndex, normalizedName, item.Code)

		count++

		// 每100条执行一次
		if count%batchSize == 0 {
			if _, err := pipe.Exec(ctx); err != nil {
				logger.Error("Failed to execute pipeline", zap.Error(err))
			}
			logger.Info("Cached stocks", zap.Int("count", count))
		}
	}

	// 执行剩余的命令
	if _, err := pipe.Exec(ctx); err != nil {
		logger.Error("Failed to execute final pipeline", zap.Error(err))
	}

	duration := time.Since(startTime)
	logger.Info("Stock cache initialized successfully",
		zap.Int("total_stocks", count),
		zap.Duration("duration", duration))

	return nil
}

// SearchStock 搜索股票（从 Redis 缓存查询）
func (s *stockService) SearchStock(c *gin.Context, query string) ([]*model.Stock, error) {
	if query == "" {
		return []*model.Stock{}, nil
	}

	// 验证搜索关键词长度
	queryLength := utf8.RuneCountInString(query)
	if queryLength < 2 {
		return nil, errors.ErrSearchQueryTooShort
	}

	ctx := c.Request.Context()

	// 判断是按代码还是按名称搜索
	if s.isStockCode(query) {
		// 按代码精确搜索
		return s.searchByCodeFromRedis(ctx, query)
	} else {
		// 按名称模糊搜索
		return s.searchByNameFromRedis(ctx, query)
	}
}

// searchByCodeFromRedis 按代码从 Redis 精确搜索
func (s *stockService) searchByCodeFromRedis(ctx context.Context, code string) ([]*model.Stock, error) {
	// 标准化代码
	code = strings.ToUpper(code)
	code = strings.TrimPrefix(code, "SH")
	code = strings.TrimPrefix(code, "SZ")

	// 从 Redis 获取股票详情
	detailKey := stockDetailPrefix + code
	data, err := s.redis.Get(ctx, detailKey).Result()
	if err == redis.Nil {
		return []*model.Stock{}, nil
	}
	if err != nil {
		logger.Error("Failed to get stock from Redis", zap.String("code", code), zap.Error(err))
		return nil, errors.ErrStockQueryFailed
	}

	var stock model.Stock
	if err := json.Unmarshal([]byte(data), &stock); err != nil {
		logger.Error("Failed to unmarshal stock", zap.String("code", code), zap.Error(err))
		return nil, errors.ErrStockParseFailed
	}

	return []*model.Stock{&stock}, nil
}

// searchByNameFromRedis 按名称从 Redis 模糊搜索
func (s *stockService) searchByNameFromRedis(ctx context.Context, name string) ([]*model.Stock, error) {
	// 标准化搜索关键词
	normalizedQuery := s.normalizeName(name)

	// 获取所有股票的标准化名称索引
	allNames, err := s.redis.HGetAll(ctx, stockNormalizedIndex).Result()
	if err != nil {
		logger.Error("Failed to get name index from Redis", zap.Error(err))
		return nil, errors.ErrStockQueryFailed
	}

	// 模糊匹配
	matchedCodes := make([]string, 0, 20)
	for normalizedName, code := range allNames {
		if strings.Contains(normalizedName, normalizedQuery) {
			matchedCodes = append(matchedCodes, code)
			if len(matchedCodes) >= 20 {
				break
			}
		}
	}

	// 批量获取股票详情
	if len(matchedCodes) == 0 {
		return []*model.Stock{}, nil
	}

	pipe := s.redis.Pipeline()
	for _, code := range matchedCodes {
		detailKey := stockDetailPrefix + code
		pipe.Get(ctx, detailKey)
	}

	results, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		logger.Error("Failed to batch get stocks from Redis", zap.Error(err))
		return nil, errors.ErrStockQueryFailed
	}

	stocks := make([]*model.Stock, 0, len(matchedCodes))
	for _, result := range results {
		cmd, ok := result.(*redis.StringCmd)
		if !ok {
			continue
		}

		data, err := cmd.Result()
		if err != nil {
			continue
		}

		var stock model.Stock
		if err := json.Unmarshal([]byte(data), &stock); err != nil {
			continue
		}

		stocks = append(stocks, &stock)
	}

	return stocks, nil
}
