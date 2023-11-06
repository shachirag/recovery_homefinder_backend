package subadminAuthorization

type VerifyOtpRequest struct {
	Email      string `json:"email" bson:"email"`
	EnteredOTP string `json:"otp" bson:"otp"`
}

type VerifyOtpResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
