package utils

import (
	"errors"
	adminAuth "recovery_homefinder_backend/dto/admin/adminAuth"
)

func ValidateLoginAdminData(data *adminAuth.LoginVerifyOtpReqDto) error {

	if StringIsEmpty(data.Email) {
		return errors.New("email cannot be empty")
	}

	if StringIsEmpty(data.Password) {
		return errors.New("password cannot be empty")
	}

	return nil
}
