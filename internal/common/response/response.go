package response

import (
	"errors"
	"net/http"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/gin-gonic/gin"
)

// Envelope is the top-level JSON shape for every response.
type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorBody  `json:"error,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// ErrorBody carries error details.
type ErrorBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// OK sends a 200 success response.
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Envelope{Success: true, Data: data})
}

// OKWithMeta sends a 200 response with additional metadata (e.g. pagination).
func OKWithMeta(c *gin.Context, data, meta interface{}) {
	c.JSON(http.StatusOK, Envelope{Success: true, Data: data, Meta: meta})
}

// Created sends a 201 response.
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Envelope{Success: true, Data: data})
}

// NoContent sends a 204 response (no body).
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error maps any error to the correct HTTP response.
// If err implements apperror.AppError the status code is taken from there;
// otherwise 500 Internal Server Error is used.
func Error(c *gin.Context, err error) {
	var appErr apperror.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.StatusCode(), Envelope{
			Success: false,
			Error:   &ErrorBody{Code: appErr.StatusCode(), Message: appErr.Error()},
		})
		return
	}
	c.JSON(http.StatusInternalServerError, Envelope{
		Success: false,
		Error:   &ErrorBody{Code: http.StatusInternalServerError, Message: "internal server error"},
	})
}

// BadRequest sends a 400 response.
func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Envelope{
		Success: false,
		Error:   &ErrorBody{Code: http.StatusBadRequest, Message: message},
	})
}

// Unauthorized sends a 401 response.
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Envelope{
		Success: false,
		Error:   &ErrorBody{Code: http.StatusUnauthorized, Message: message},
	})
}

// Forbidden sends a 403 response.
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Envelope{
		Success: false,
		Error:   &ErrorBody{Code: http.StatusForbidden, Message: message},
	})
}

// NotFound sends a 404 response.
func NotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, Envelope{
		Success: false,
		Error:   &ErrorBody{Code: http.StatusNotFound, Message: message},
	})
}
