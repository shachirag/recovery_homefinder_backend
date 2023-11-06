package utils

import (
	"errors"
	adminAuth "recovery_homefinder_backend/dto/admin/adminAuth"
)

func ValidateLoginAdminData(data *adminAuth.LoginVerifyOtpReqDto) error {

	if StringIsEmpty(data.Email) {
		return errors.New("email cannot be empty")
	}

	return nil
}
