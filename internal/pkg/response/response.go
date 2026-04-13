package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一 API 响应结构
type Response struct {
	Code    int         `json:"code"`    // 业务状态码（0 表示成功）
	Message string      `json:"message"` // 响应消息
	Data    interface{} `json:"data"`    // 响应数据
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Error 返回错误响应
func Error(c *gin.Context, httpCode int, errCode int, message string) {
	c.JSON(httpCode, Response{
		Code:    errCode,
		Message: message,
		Data:    nil,
	})
}

// BadRequest 返回请求参数错误响应（HTTP 400）
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, 10001, message)
}

// Unauthorized 返回未认证错误响应（HTTP 401）
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, 10002, message)
}

// Forbidden 返回无权限错误响应（HTTP 403）
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, 10003, message)
}

// NotFound 返回资源不存在错误响应（HTTP 404）
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, 30001, message)
}

// InternalError 返回服务器内部错误响应（HTTP 500）
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, 50000, message)
}
