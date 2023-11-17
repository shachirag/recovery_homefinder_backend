package adminAuthentication

import (
	"context"
	"fmt"
	"recovery_homefinder_backend/database"
	adminAuth "recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary send 6 digit otp for Login Admin
// @Description send 6 digit otp for Login Admin
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.LoginAdminReqDto true "send 6 digit otp for Login Admin"
// @Produce json
// @Success 200 {object} adminAuth.LoginAdminResDto
// @Router /admin-subadmin/login [post]
func LoginAdmin(c *fiber.Ctx) error {
	var (
		adminColl    = database.GetCollection("admin")
		subadminColl = database.GetCollection("subadmin")
		otpColl      = database.GetCollection("otp")
		data         adminAuth.LoginAdminReqDto
		admin        entity.AdminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the user with email address in admin collection
	err = adminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&admin)
	if err != nil {
		// If not found in admin collection, check subadmin collection
		err = subadminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&admin)
		if err != nil {
			// Check if there is no documents found error in both collections
			if err == mongo.ErrNoDocuments {
				return c.Status(404).JSON(adminAuth.LoginAdminResDto{
					Status:  false,
					Message: "No data found",
				})
			}

			return c.Status(500).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Internal server error while getting the admin/subadmin: " + err.Error(),
			})
		}
	}

	// Checking if passwords match
	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	// Generate a 6-digit OTP
	otp := utils.Generate6DigitOtp()
	fmt.Println(otp)
	// Store the OTP in the forgotPassword collection
	otpData := entity.OtpEntity{
		Id:        primitive.NewObjectID(),
		Otp:       otp,
		Email:     data.Email,
		CreatedAt: time.Now().UTC(),
	}

	_, err = otpColl.InsertOne(ctx, otpData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.CustomerForgotPasswordResDto{
			Status:  false,
			Message: "Failed to store OTP in the database: " + err.Error(),
		})
	}

	// Send OTP to the provided email
	_, err = utils.SendEmail(data.Email, otp)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Internal server error while sending OTP via email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.LoginAdminResDto{
		Status:  true,
		Message: "Successfully sent 6-digit OTP.",
	})
}
