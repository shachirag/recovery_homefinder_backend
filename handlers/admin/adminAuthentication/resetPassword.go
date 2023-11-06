package adminAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Reset Customer Password
// @Description Reset customer password after OTP verification
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.ResetPasswordAfterOtpReqDto true "Reset customer password"
// @Produce json
// @Success 200 {object} adminAuth.ResetPasswordAfterOtpResDto
// @Router /admin/reset-password [put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		adminColl = database.GetCollection("admin")
		data      adminAuth.ResetPasswordAfterOtpReqDto
		admin     entity.AdminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the admin with email address from client
	err = adminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&admin)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(adminAuth.ResetPasswordAfterOtpResDto{
				Status:  false,
				Message: "No admin found",
			})
		}

		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the admin: " + err.Error(),
		})
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	// Update the customer password in the database
	_, err = adminColl.UpdateOne(ctx, bson.M{"_id": admin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to update password in the database: " + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.ResetPasswordAfterOtpResDto{
		Status:  true,
		Message: "Password updated successfully after OTP verification",
	})
}
