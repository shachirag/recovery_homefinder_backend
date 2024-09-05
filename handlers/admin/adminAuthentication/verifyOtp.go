package adminAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Verify admin OTP
// @Description Verify the entered 6 digit OTP
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.VerifyOtpRequest true "Verify 6 digit OTP"
// @Produce json
// @Success 200 {object} adminAuth.VerifyOtpResponse
// @Router /admin-subadmin/verify-otp [post]
func VerifyOtp(c *fiber.Ctx) error {
	var (
		otpColl = database.GetCollection("otp")
		data    adminAuth.VerifyOtpRequest
		otpData entity.OtpEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.VerifyOtpResponse{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(adminAuth.VerifyOtpResponse{
			Status:  false,
			Message: "OTP is required",
		})
	}

	smallEmail := strings.ToLower(data.Email)

	// Find the admin with email address from client
	err = otpColl.FindOne(ctx, bson.M{"email": smallEmail}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(adminAuth.VerifyOtpResponse{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(adminAuth.VerifyOtpResponse{
			Status:  false,
			Message: "Internal server error, while getting the admin: " + err.Error(),
		})
	}

	// Compare the entered OTP with the OTP from the database
	if data.EnteredOTP != otpData.Otp {
		return c.Status(400).JSON(adminAuth.VerifyOtpResponse{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	return c.Status(200).JSON(adminAuth.VerifyOtpResponse{
		Status:  true,
		Message: "OTP verified successfully",
	})
}
