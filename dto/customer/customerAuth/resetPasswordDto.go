package customerAuth

type ResetPasswordAfterOtpReqDto struct {
	Email           string `json:"email" bson:"email"`
	NewPassword     string `json:"newPassword" bson:"newPassword"`
	ConfirmPassword string `json:"confirmPassword" bson:"confirmPassword"`
}

type ResetPasswordAfterOtpResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
