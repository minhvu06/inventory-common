package model

// BaseResponse là struct dùng chung cho tất cả API
type BaseResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

// Success tạo response thành công
func Success[T any](data T) *BaseResponse[T] {
	return &BaseResponse[T]{
		Code:    0,
		Message: "Thành công",
		Data:    data,
	}
}

// Error tạo response lỗi
func Error[T any](code int, msg string) *BaseResponse[T] {
	return &BaseResponse[T]{
		Code:    code,
		Message: msg,
		Data:    *new(T),
	}
}
