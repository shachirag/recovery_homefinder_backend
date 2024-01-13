package customerAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Reset customer Password after OTP Verification
// @Description Reset customer password after OTP verification using the new password and confirm password
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.ResetPasswordAfterOtpReqDto true "Reset customer password after OTP verification"
// @Produce json
// @Success 200 {object} customerAuth.ResetPasswordAfterOtpResDto
// @Router /customer/reset-password [Put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customers")
		data         customerAuth.ResetPasswordAfterOtpReqDto
		customer     entity.CustomerEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the user with email address from client
	err = customerColl.FindOne(ctx, bson.M{"email": data.Email, "isDeleted": false}).Decode(&customer)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(customerAuth.ResetPasswordAfterOtpResDto{
				Status:  false,
				Message: "No customer found",
			})
		}

		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	// Update the admin's password in the database
	_, err = customerColl.UpdateOne(ctx, bson.M{"_id": customer.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to update password in the database: " + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.ResetPasswordAfterOtpResDto{
		Status:  true,
		Message: "Password updated successfully after OTP verification",
	})
}
