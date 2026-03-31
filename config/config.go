package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Logger   LoggerConfig
	Worker   WorkerConfig
	SMS      SMSConfig
	LLM      LLMConfig
	COS      COSConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int
	ConnMaxIdleTime int
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret               string
	MaxAge               int
	LoginStateExpiration int
}

type LoggerConfig struct {
	AppFilePath    string
	APIFilePath    string
	WorkerFilePath string
	MaxSize        int
	MaxBackups     int
	MaxAge         int
	Compress       bool
	Level          string
}

type WorkerConfig struct {
	Port        string
	WorkerCount int
	QueueSize   int
}

type SMSConfig struct {
	SecretID   string
	SecretKey  string
	AppID      string
	SignName   string
	TemplateID string
	Region     string
}

type LLMConfig struct {
	APIKey  string
	ModelID string
}

type COSConfig struct {
	SecretID   string // 腾讯云 COS SecretId
	SecretKey  string // 腾讯云 COS SecretKey
	BucketName string
	BucketHost string // Bucket 访问域名，如 https://bucket-xxx.cos.ap-guangzhou.myqcloud.com
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables or defaults")
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Mode: getEnv("SERVER_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "3306"),
			User:            getEnv("DB_USER", "root"),
			Password:        getEnv("DB_PASSWORD", "password"),
			DBName:          getEnv("DB_NAME", "zx_db"),
			MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
			MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 100),
			ConnMaxLifetime: getEnvAsInt("DB_CONN_MAX_LIFETIME", 3600),
			ConnMaxIdleTime: getEnvAsInt("DB_CONN_MAX_IDLE_TIME", 1800),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:               getEnv("JWT_SECRET", "default-secret"),
			MaxAge:               getEnvAsInt("JWT_MAX_AGE", 30*24*3600),
			LoginStateExpiration: getEnvAsInt("JWT_LOGIN_STATE_EXPIRATION", 30*24*3600),
		},
		Logger: LoggerConfig{
			AppFilePath:    getEnv("LOG_APP_FILE_PATH", "logs/app.log"),
			APIFilePath:    getEnv("LOG_API_FILE_PATH", "logs/api.log"),
			WorkerFilePath: getEnv("LOG_WORKER_FILE_PATH", "logs/worker.log"),
			MaxSize:        getEnvAsInt("LOG_MAX_SIZE", 100),
			MaxBackups:     getEnvAsInt("LOG_MAX_BACKUPS", 3),
			MaxAge:         getEnvAsInt("LOG_MAX_AGE", 28),
			Compress:       getEnvAsBool("LOG_COMPRESS", true),
			Level:          getEnv("LOG_LEVEL", "info"),
		},
		Worker: WorkerConfig{
			Port:        getEnv("WORKER_PORT", "8081"),
			WorkerCount: getEnvAsInt("WORKER_COUNT", 10),
			QueueSize:   getEnvAsInt("WORKER_QUEUE_SIZE", 100),
		},
		SMS: SMSConfig{
			SecretID:   getEnv("TENCENTCLOUD_SECRET_ID", ""),
			SecretKey:  getEnv("TENCENTCLOUD_SECRET_KEY", ""),
			AppID:      getEnv("SMS_APP_ID", ""),
			SignName:   getEnv("SMS_SIGN_NAME", ""),
			TemplateID: getEnv("SMS_TEMPLATE_ID", ""),
			Region:     getEnv("SMS_REGION", "ap-guangzhou"),
		},
		LLM: LLMConfig{
			APIKey:  getEnv("SIRAY_API_KEY", ""),
			ModelID: getEnv("SIRAY_MODEL_ID", "openai/gpt-5.2"),
		},
		COS: COSConfig{
			SecretID:   getEnv("TENCENTCLOUD_SECRET_ID", ""),
			SecretKey:  getEnv("TENCENTCLOUD_SECRET_KEY", ""),
			BucketName: getEnv("TENCENTCLOUD_BUCKET_NAME", ""),
			BucketHost: getEnv("TENCENTCLOUD_ORIGIN", ""),
		},
	}
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s&readTimeout=30s&writeTimeout=30s",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.DBName,
	)
}

func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", c.Redis.Host, c.Redis.Port)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if value, err := strconv.ParseBool(valueStr); err == nil {
		return value
	}
	return defaultValue
}
