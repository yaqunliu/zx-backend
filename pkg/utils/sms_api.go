package utils

import (
	"errors"
	"fmt"
	"zx-backend/config"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	sdkErrors "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

// SMSClient 短信客户端
type SMSClient struct {
	client     *sms.Client
	appID      string
	signName   string
	templateID string
}

// NewSMSClient 创建短信客户端
func NewSMSClient(cfg *config.SMSConfig) (*SMSClient, error) {
	// 实例化认证对象
	credential := common.NewCredential(
		cfg.SecretID,
		cfg.SecretKey,
	)

	// 实例化客户端配置对象
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.ReqMethod = "POST"
	cpf.HttpProfile.ReqTimeout = 60
	cpf.HttpProfile.Endpoint = "sms.tencentcloudapi.com"
	cpf.SignMethod = "HmacSHA1"

	// 实例化SMS客户端
	client, err := sms.NewClient(credential, cfg.Region, cpf)
	if err != nil {
		return nil, fmt.Errorf("failed to create SMS client: %w", err)
	}

	return &SMSClient{
		client:     client,
		appID:      cfg.AppID,
		signName:   cfg.SignName,
		templateID: cfg.TemplateID,
	}, nil
}

// SendSMS 发送短信
// phoneNumber: 手机号码，格式如 "+8613711112222"
// templateParams: 模板参数，如验证码等
func (c *SMSClient) SendSMS(phoneNumber string, templateParams []string) error {
	request := sms.NewSendSmsRequest()

	// 短信应用ID
	request.SmsSdkAppId = common.StringPtr(c.appID)

	// 短信签名内容
	request.SignName = common.StringPtr(c.signName)

	// 模板ID
	request.TemplateId = common.StringPtr(c.templateID)

	// 模板参数
	request.TemplateParamSet = common.StringPtrs(templateParams)

	// 下发手机号码
	request.PhoneNumberSet = common.StringPtrs([]string{phoneNumber})

	// 发送短信
	response, err := c.client.SendSms(request)
	if err != nil {
		var sdkErr *sdkErrors.TencentCloudSDKError
		if errors.As(err, &sdkErr) {
			return fmt.Errorf("SMS API error: %s, %s", sdkErr.Code, sdkErr.Message)
		}
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	// 检查发送结果
	if response.Response.SendStatusSet != nil && len(response.Response.SendStatusSet) > 0 {
		status := response.Response.SendStatusSet[0]
		if status.Code != nil && *status.Code != "Ok" {
			return fmt.Errorf("SMS send failed: code=%s, message=%s",
				*status.Code, *status.Message)
		}
	}

	return nil
}

// SendVerificationCode 发送验证码短信（便捷方法）
// phoneNumber: 手机号码，不带国家码，如 "13711112222"
// code: 验证码
func (c *SMSClient) SendVerificationCode(phoneNumber, code string) error {
	// 添加国家码
	fullPhoneNumber := "+86" + phoneNumber
	return c.SendSMS(fullPhoneNumber, []string{code})
}
