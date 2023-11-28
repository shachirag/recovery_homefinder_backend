package utils

import (
	"errors"
	"recovery_homefinder_backend/dto/customer/customerAuth"
)

func ValidateSocialId(data *customerAuth.SocialLoginCustomerReqDto) error {

	if StringIsEmpty(data.SocialId) {
		return errors.New("socialId cannot be empty")
	}

	return nil
}
