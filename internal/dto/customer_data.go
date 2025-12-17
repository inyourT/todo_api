package dto

type CustomerData struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type CreateCustomerRequest struct {
	Code string `json:"code" binding:"required"`
	Name string `json:"name" binding:"required"`
}

type UpdateCustomerRequest struct {
	ID   string `json:"-"`
	Code string `json:"code" binding:"required"`
	Name string `json:"name" binding:"required"`
}
