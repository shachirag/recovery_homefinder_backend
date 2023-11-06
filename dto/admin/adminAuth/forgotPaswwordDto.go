package adminAuth

type AdminForgotPassword struct {
	Email string `json:"email" bson:"email"`
}

type AdminForgotPasswordResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
