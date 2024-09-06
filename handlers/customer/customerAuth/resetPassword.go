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
// @Router /customer/reset-password [put]
func ResetPasswordAfterOtp(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customers")
		subadminColl = database.GetCollection("subadmin")
		data         customerAuth.ResetPasswordAfterOtpReqDto
		customer     entity.CustomerEntity
		subadmin     entity.SubadminEntity
		role         string
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	customerFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}, "isDeleted": false}

	err = customerColl.FindOne(ctx, customerFilter).Decode(&customer)
	if err == mongo.ErrNoDocuments {
		subadminFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}
		err = subadminColl.FindOne(ctx, subadminFilter).Decode(&subadmin)
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(customerAuth.CustomerForgotPasswordResDto{
				Status:  false,
				Message: "No customer found",
			})
		} else if err != nil {
			return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
				Status:  false,
				Message: "Internal server error, while getting the subadmin: " + err.Error(),
			})
		}
		role = "subadmin"
	} else if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: "Internal server error, while getting the customer: " + err.Error(),
		})
	} else {
		role = "customer"
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(data.NewPassword)
	if err != nil {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	var updateResult *mongo.UpdateResult
	var updateErr error
	if role == "customer" {
		updateResult, updateErr = customerColl.UpdateOne(ctx, bson.M{"_id": customer.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	} else {
		updateResult, updateErr = subadminColl.UpdateOne(ctx, bson.M{"_id": subadmin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
	}

	if updateErr != nil {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Failed to update password in the database: " + updateErr.Error(),
		})
	}

	if updateResult.ModifiedCount == 0 {
		return c.Status(500).JSON(customerAuth.ResetPasswordAfterOtpResDto{
			Status:  false,
			Message: "Password update failed: No documents were modified.",
		})
	}

	return c.Status(200).JSON(customerAuth.ResetPasswordAfterOtpResDto{
		Status:  true,
		Message: "Password updated successfully after OTP verification",
	})
}
