package response

import "github.com/gin-gonic/gin"

type successBody struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type errorBody struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
}

// OK sends a 200 JSON response
func OK(c *gin.Context, data interface{}) {
	c.JSON(200, successBody{Success: true, Data: data})
}

// Created sends a 201 JSON response
func Created(c *gin.Context, data interface{}) {
	c.JSON(201, successBody{Success: true, Data: data})
}

// Message sends a 200 response with only a message string
func Message(c *gin.Context, msg string) {
	c.JSON(200, successBody{Success: true, Message: msg})
}

// BadRequest sends a 400 error response
func BadRequest(c *gin.Context, err string) {
	c.JSON(400, errorBody{Success: false, Error: err})
}

// Unauthorized sends a 401 error response
func Unauthorized(c *gin.Context) {
	c.JSON(401, errorBody{Success: false, Error: "unauthorized"})
}

// Forbidden sends a 403 error response
func Forbidden(c *gin.Context) {
	c.JSON(403, errorBody{Success: false, Error: "forbidden"})
}

// NotFound sends a 404 error response
func NotFound(c *gin.Context, resource string) {
	c.JSON(404, errorBody{Success: false, Error: resource + " not found"})
}

// InternalError sends a 500 error response
func InternalError(c *gin.Context) {
	c.JSON(500, errorBody{Success: false, Error: "internal server error"})
}
