package customerAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Verify customer OTP
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.VerifyOtpReqDto true "Verify 6 digit OTP"
// @Produce json
// @Success 200 {object} customerAuth.VerifyOtpResDto
// @Router /customer/verify-otp [post]
func VerifyOtp(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    customerAuth.VerifyOtpReqDto
		otpData entity.OtpEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.VerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(customerAuth.VerifyOtpResDto{
			Status:  false,
			Message: "Entered OTP is required",
		})
	}

	// Find the user with email address from client
	err = otpColl.FindOne(ctx, bson.M{"email": data.Email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.VerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(customerAuth.VerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Compare the entered OTP with the OTP from the database
	if data.EnteredOTP != otpData.Otp {

		return c.Status(400).JSON(customerAuth.VerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	// At this point, the OTP is valid, and you can proceed with further actions if needed.
	// For example, you can reset the password for the user or mark the OTP as verified in the database.

	return c.Status(200).JSON(customerAuth.VerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
