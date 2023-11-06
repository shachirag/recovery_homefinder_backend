package adminAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Forgot admin Password
// @Description Send 6 digit OTP to email
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.AdminForgotPassword true "Send 6 digit OTP to email"
// @Produce json
// @Success 200 {object} adminAuth.AdminForgotPasswordResDto
// @Router /admin/forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	var (
		adminColl = database.GetCollection("admin")
		otpColl   = database.GetCollection("otp")
		data      adminAuth.AdminForgotPassword
		admin     entity.AdminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminForgotPasswordResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the admin with email address from client
	err = adminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&admin)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(adminAuth.AdminForgotPasswordResDto{
				Status:  false,
				Message: "No admin found",
			})
		}

		return c.Status(500).JSON(adminAuth.AdminForgotPasswordResDto{
			Status:  false,
			Message: "Internal server error, while getting the admin: " + err.Error(),
		})
	}

	// Generate 4-digit OTP
	otp := utils.Generate6DigitOtp()

	// Store the OTP in the forgotPassword collection
	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.AdminForgotPasswordResDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	// Sending email to the recipient with the OTP
	_, err = utils.SendEmail(data.Email, otp)
	if err != nil {
		return c.Status(500).JSON(adminAuth.AdminForgotPasswordResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.AdminForgotPasswordResDto{
		Status:  true,
		Message: "Successfully send 6 digit OTP.",
	})
}
