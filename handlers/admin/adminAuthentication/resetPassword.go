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
// @Router /admin-subadmin/reset-password [put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		data  adminAuth.ResetPasswordAfterOtpReqDto
		admin entity.AdminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Get admin and subadmin collections
	adminColl := database.GetCollection("admin")
	subadminColl := database.GetCollection("subadmin")

	// Search for email in admin collection
	err = adminColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}).Decode(&admin)
	if err == nil {
		// Email found in admin collection, update password
		return updatePassword(c, adminColl, admin, data)
	} else if err != mongo.ErrNoDocuments {
		// Error occurred while searching in admin collection
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the admin: " + err.Error(),
		})
	}

	// Search for email in subadmin collection
	err = subadminColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}).Decode(&admin)
	if err == nil {
		// Email found in subadmin collection, update password
		return updatePassword(c, subadminColl, admin, data)
	} else if err != mongo.ErrNoDocuments {
		// Error occurred while searching in subadmin collection
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the subadmin: " + err.Error(),
		})
	}

	// Email not found in both collections
	return c.Status(404).JSON(adminAuth.ResetPasswordAfterOtpResDto{
		Status:  false,
		Message: "No admin or subadmin found with the provided email",
	})
}

func updatePassword(c *fiber.Ctx, collection *mongo.Collection, admin entity.AdminEntity, data adminAuth.ResetPasswordAfterOtpReqDto) error {
	// Hash the new password
	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	// Update the password in the database
	_, err = collection.UpdateOne(ctx, bson.M{"_id": admin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	if err != nil {
		return c.Status(500).JSON(adminAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to update password in the database: " + err.Error(),
		})
	}

	// Log the updated password
	return c.Status(200).JSON(adminAuth.ResetPasswordAfterOtpResDto{
		Status:  true,
		Message: "Password updated successfully after OTP verification",
	})
}
