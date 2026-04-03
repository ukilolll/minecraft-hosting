package payment

type body struct{
	Amount float64 `json:"amount" binding:"required"`
}