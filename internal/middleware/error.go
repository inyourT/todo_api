package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/inyourT/todo_api/internal/domain"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		switch err {
		case domain.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
		case domain.ErrCustomerCodeAlReadyExist:
			c.JSON(http.StatusConflict, gin.H{
				"message": err.Error(),
			})
		case domain.ErrCustomerNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"message": err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": err.Error(),
			})
		}
	}
}
