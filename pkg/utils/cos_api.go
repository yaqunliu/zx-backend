package utils

import (
	"context"
	"fmt"
	"net/http"
	neturl "net/url"
	"os"
	"time"
	"zx-backend/config"

	cos "github.com/tencentyun/cos-go-sdk-v5"
)

// APIPkg 对象存储上传接口（当前实现为腾讯云 COS）
type APIPkg interface {
	PutFile(filePath, fileName, mimeType string) (url string, err error)
}

type cosAPIImpl struct {
	ctx context.Context
	cfg *config.COSConfig
}

// NewCOSAPI 创建腾讯云 COS 上传客户端
func NewCOSAPI(c context.Context, cfg *config.COSConfig) APIPkg {
	return &cosAPIImpl{ctx: c, cfg: cfg}
}

const downloadExpiration = 24 * 7 // 7天

func (c *cosAPIImpl) PutFile(filePath, fileName, mimeType string) (url string, err error) {
	ctx := c.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	f, readFileErr := os.Open(filePath)
	if readFileErr != nil {
		return "", readFileErr
	}
	defer f.Close()

	if c.cfg.BucketHost == "" {
		return "", fmt.Errorf("COS BucketHost is empty")
	}

	bucketURL, parseErr := neturl.Parse(c.cfg.BucketHost)
	if parseErr != nil {
		return "", parseErr
	}

	baseURL := &cos.BaseURL{BucketURL: bucketURL}
	client := cos.NewClient(baseURL, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  c.cfg.SecretID,
			SecretKey: c.cfg.SecretKey,
		},
	})

	_, err = client.Object.PutFromFile(ctx, fileName, filePath, &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: mimeType,
		},
	})
	if err != nil {
		return "", err
	}

	presignedURL, err := client.Object.GetPresignedURL(
		ctx,
		http.MethodGet,
		fileName,
		c.cfg.SecretID,
		c.cfg.SecretKey,
		time.Hour*downloadExpiration,
		nil,
	)
	if err != nil {
		return "", err
	}

	return presignedURL.String(), nil
}
