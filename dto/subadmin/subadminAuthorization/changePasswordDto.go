package subadminAuthorization

type ChangeSubadminPasswordReqDto struct {
	CurrentPassword string `json:"currentPassword" bson:"currentPassword"`
	NewPassword     string `json:"newPassword" bson:"newPassword"`
	ConfirmPassword string `json:"confirmPassword" bson:"confirmPassword"`
}

// ChangeSubadminPasswordRes represents the response for changing subadmin password.
type ChangeSubadminPasswordResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
