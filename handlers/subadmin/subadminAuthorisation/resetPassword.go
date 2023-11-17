package subadminAuth

// import (
// 	"recovery_homefinder_backend/database"
// 	"recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
// 	"recovery_homefinder_backend/entity"
// 	"recovery_homefinder_backend/utils"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary Reset Customer Password
// // @Description Reset customer password after OTP verification
// // @Tags subadmin authorization
// // @Accept application/json
// // @Param subadmin body subadminAuthorization.ResetPasswordAfterOtpReqDto true "Reset customer password"
// // @Produce json
// // @Success 200 {object} subadminAuthorization.ResetPasswordAfterOtpResDto
// // @Router /subadmin/reset-password [put]
// func ResetPasswordAfterOtp(c *fiber.Ctx) error {
// 	var (
// 		subadminColl = database.GetCollection("subadmin")
// 		data      subadminAuthorization.ResetPasswordAfterOtpReqDto
// 		subadmin     entity.SubadminEntity
// 	)

// 	// Parsing the request body
// 	err := c.BodyParser(&data)
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.ResetPasswordAfterOtpResDto{
// 			Status:  false,
// 			Message: err.Error(),
// 		})
// 	}

// 	// Find the subadmin with email address from client
// 	err = subadminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&subadmin)
// 	if err != nil {
// 		// Check if there is no documents found error
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(404).JSON(subadminAuthorization.ResetPasswordAfterOtpResDto{
// 				Status:  false,
// 				Message: "No subadmin found",
// 			})
// 		}

// 		return c.Status(500).JSON(subadminAuthorization.ResetPasswordAfterOtpResDto{
// 			Status:  false,
// 			Message: "Internal server error, while getting the subadmin: " + err.Error(),
// 		})
// 	}

// 	// Hash the new password
// 	hashedPassword, err := utils.HashPassword(data.NewPassword)
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.ResetPasswordAfterOtpResDto{
// 			Status:  false,
// 			Message: "Failed to hash the password: " + err.Error(),
// 		})
// 	}

// 	// Update the subadmin password in the database
// 	_, err = subadminColl.UpdateOne(ctx, bson.M{"_id": subadmin.Id}, bson.M{"$set": bson.M{"password": hashedPassword}})
// 	if err != nil {
// 		return c.Status(500).JSON(subadminAuthorization.ResetPasswordAfterOtpResDto{
// 			Status:  false,
// 			Message: "Failed to update password in the database: " + err.Error(),
// 		})
// 	}

// 	return c.Status(200).JSON(subadminAuthorization.ResetPasswordAfterOtpResDto{
// 		Status:  true,
// 		Message: "Password updated successfully after OTP verification",
// 	})
// }
