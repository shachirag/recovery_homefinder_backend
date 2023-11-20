package customerAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Social Signup customer
// @Description Social SignupCustomer
// @Tags customer authorization
// @Param signup body customerAuth.SocialCustomerReqDto true "send 6 digit otp to email for signup"
// @Produce json
// @Success 200 {object} customerAuth.SocialCustomerResponseDto
// @Router /customer/social-signup [post]
func SocialSignupCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customers")
		otpColl      = database.GetCollection("otp")
		data         customerAuth.SocialCustomerReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Check if email is not already used
	filter := bson.M{
		"email": strings.ToLower(data.Email),
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	// Generate a 6-digit OTP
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
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: "failed to store OTP in the database: " + err.Error(),
		})
	}
	// Send OTP to the provided email
	_, err = utils.SendEmail(data.Email, otp)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: "failed to send OTP email: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.SocialCustomerResponseDto{
		Status:  true,
		Message: "otp send successfully",
	})
}
