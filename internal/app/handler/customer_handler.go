package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/inyourT/todo_api/internal/domain"
	"github.com/inyourT/todo_api/internal/dto"
)

type CustomerHandler struct {
	customerService domain.CustomerService
}

func NewCustomerHandler(customerService domain.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
	}
}

func (ch *CustomerHandler) FindAll(ctx *gin.Context) {
	result, err := ch.customerService.FindAll(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (ch *CustomerHandler) FindByID(ctx *gin.Context) {
	id := ctx.Param("id")

	result, err := ch.customerService.FindByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (ch *CustomerHandler) Create(ctx *gin.Context) {
	var req dto.CreateCustomerRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(domain.ErrValidation)
		return
	}

	if err := ch.customerService.Create(ctx.Request.Context(), req); err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Customer created successfully",
	})
}

func (ch *CustomerHandler) Update(ctx *gin.Context) {
	id := ctx.Param("id")

	var req dto.UpdateCustomerRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	req.ID = id

	if err := ch.customerService.Update(ctx.Request.Context(), req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Customer updated successfully",
	})
}

func (ch *CustomerHandler) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := ch.customerService.Delete(ctx.Request.Context(), id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Customer deleted successfully",
	})

}
