package errors

import "fmt"

// AppError 自定义应用错误
type AppError struct {
	Code    int    `json:"code"`
	Key     string `json:"key"`
	Message string `json:"message"`
	MessageEn string `json:"message_en,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Key, e.Message)
}

// New 创建一个新的应用错误
func New(code int, key, message, messageEn string) *AppError {
	return &AppError{
		Code:      code,
		Key:       key,
		Message:   message,
		MessageEn: messageEn,
	}
}

// Is 判断错误是否匹配
func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}
