package response

import "github.com/gin-gonic/gin"

type Meta struct {
	Limit       int    `json:"limit"`
	Pointer     uint   `json:"pointer"`
	NextPointer *uint  `json:"next_pointer"`
	Search      string `json:"search,omitempty"`
}

func Success(c *gin.Context, status int, message string, data any) {
	c.JSON(status, gin.H{"message": message, "data": data})
}

func SuccessWithMeta(c *gin.Context, status int, message string, data any, meta Meta) {
	c.JSON(status, gin.H{"message": message, "data": data, "meta": meta})
}

func Error(c *gin.Context, status int, message string, errors any) {
	c.JSON(status, gin.H{"message": message, "errors": errors})
}
