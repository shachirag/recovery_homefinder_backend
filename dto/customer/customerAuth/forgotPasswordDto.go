package customerAuth

type CustomerForgotPasswordReqDto struct {
	Email string `json:"email" bson:"email"`
}

type CustomerForgotPasswordResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
