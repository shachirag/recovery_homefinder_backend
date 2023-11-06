package subadminAuthorization

type SubadminForgotPassword struct {
	Email string `json:"email" bson:"email"`
}

type SubadminForgotPasswordResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
