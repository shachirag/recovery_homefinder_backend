package subadminAuthorization

type ResetPasswordAfterOtpReqDto struct {
	Email           string `json:"email" bson:"email"`
	NewPassword     string `json:"password" bson:"password"`
	ConfirmPassword string `json:"confirmPassword" bson:"confirmPassword"`
}

type ResetPasswordAfterOtpResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
