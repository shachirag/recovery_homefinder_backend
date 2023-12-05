package utils

import (
	"errors"
	"recovery_homefinder_backend/dto/customer/customerAuth"
)

func ValidateEmailCustomerData(data *customerAuth.SocialCustomerReqDto) error {

	if StringIsEmpty(data.Email) {
		return errors.New("email cannot be empty")
	}

	if StringIsEmpty(data.Name) {
		return errors.New("name cannot be empty")
	}

	if StringIsEmpty(data.Type) {
		return errors.New("type cannot be empty")
	}

	if StringIsEmpty(data.SocialId) {
		return errors.New("socialId cannot be empty")
	}

	return nil
}
