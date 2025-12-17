package router

import (
	"github.com/gin-gonic/gin"
	"github.com/inyourT/todo_api/internal/app/handler"
)

func CustomerRouter(r *gin.Engine, h *handler.CustomerHandler) {
	customers := r.Group("/customers")
	{
		customers.GET("", h.FindAll)
		customers.GET("/:id", h.FindByID)
		customers.POST("", h.Create)
		customers.PUT("/:id", h.Update)
		customers.DELETE("/:id", h.Delete)
	}
}
