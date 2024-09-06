package adminAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Resend OTP
// @Description Resend 6 digit OTP to email
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.ResendOtpReqDto true "Resend 6 digit OTP to email"
// @Produce json
// @Success 200 {object} adminAuth.ResendOtpResDto
// @Router /resend-otp [post]
func ResendOTP(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    adminAuth.ResendOtpReqDto
		otpData entity.OtpEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ResendOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the existing OTP data for the provided email
	err = otpColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}).Decode(&otpData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.ResendOtpResDto{
				Status:  false,
				Message: "No OTP found for the provided email. Please request a new OTP.",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ResendOtpResDto{
			Status:  false,
			Message: "Internal server error while fetching OTP data: " + err.Error(),
		})
	}

	// Generate a new 6-digit OTP
	newOTP := utils.Generate6DigitOtp()

	// Update the existing OTP with the new OTP and reset the creation time
	otpData.Otp = newOTP
	otpData.CreatedAt = time.Now().UTC()

	update := bson.M{"$set": bson.M{"otp": newOTP, "createdAt": otpData.CreatedAt}}

	_, err = otpColl.UpdateOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ResendOtpResDto{
			Status:  false,
			Message: "Failed to update OTP in the database: " + err.Error(),
		})
	}
	// fmt.Print(newOTP)
	// Resending email to the recipient with the new OTP
	err = utils.SendResendOtpTransactionalEmail(data.Email, newOTP)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ResendOtpResDto{
			Status:  false,
			Message: "Internal server error while resending email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.ResendOtpResDto{
		Status:  true,
		Message: "Successfully resent 6 digit OTP.",
	})
}
