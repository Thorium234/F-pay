package common

import "github.com/gin-gonic/gin"

type ErrorBody struct {
	Code    string      `json:"code"`
	Details interface{} `json:"details,omitempty"`
}

type Response struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Error      *ErrorBody  `json:"error,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
}

func OK(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, Response{Success: true, Message: message, Data: data})
}

func OKPage(c *gin.Context, status int, message string, data interface{}, pagination interface{}) {
	c.JSON(status, Response{Success: true, Message: message, Data: data, Pagination: pagination})
}

func Fail(c *gin.Context, status int, code, message string, details interface{}) {
	c.JSON(status, Response{Success: false, Message: message, Error: &ErrorBody{Code: code, Details: details}})
}
