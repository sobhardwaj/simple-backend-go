package api

import (
	"time"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	PublishedAt time.Time `json:"published_at"`
	ISBN        string    `json:"isbn"`
}

type CreateBookRequest struct {
	Title       string    `json:"title" binding:"required"`
	Author      string    `json:"author" binding:"required"`
	PublishedAt time.Time `json:"published_at" binding:"required"`
	ISBN        string    `json:"isbn" binding:"required"`
}

type UpdateBookRequest struct {
	Title       *string    `json:"title,omitempty"`
	Author      *string    `json:"author,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	ISBN        *string    `json:"isbn,omitempty"`
}

type JsonResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func ResponseJSON(c *gin.Context, status int, message string, data any) {
	response := JsonResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}
	c.JSON(status, response)
}

// func NewErrorResponse(c *gin.Context, statusCode int, message string) {
// 	c.AbortWithStatusJSON(statusCode, ErrorResponse{Message: message})
// }
