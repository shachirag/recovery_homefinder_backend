package subadminAuth

import (
	"context"
	"recovery_homefinder_backend/database"
	subadminAuthorization "recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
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

// @Summary send 6 digit otp for Login SubAdmin
// @Description send 6 digit otp for Login SubAdmin
// @Tags subadmin authorization
// @Accept application/json
// @Param subadmin body subadminAuthorization.LoginSubadminReqDto true "send 6 digit otp for Login SubAdmin"
// @Produce json
// @Success 200 {object} subadminAuthorization.LoginSubadminResDto
// @Router /subadmin/login [post]
func LoginAdmin(c *fiber.Ctx) error {
	var (
		subadminColl = database.GetCollection("subadmin")
		otpColl      = database.GetCollection("otp")
		data         subadminAuthorization.LoginSubadminReqDto
		subadmin        entity.SubadminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(subadminAuthorization.LoginSubadminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the user with email address from client
	err = subadminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&subadmin)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(subadminAuthorization.LoginSubadminResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(subadminAuthorization.LoginSubadminResDto{
			Status:  false,
			Message: "Internal server error, while getting the subadmin: " + err.Error(),
		})
	}
	// Checking if passwords match
	err = bcrypt.CompareHashAndPassword([]byte(subadmin.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(subadminAuthorization.LoginSubadminResDto{
			Status:  false,
			Message: "Invalid credentials",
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
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.LoginSubadminResDto{
			Status:  false,
			Message: "failed to store OTP in the database: " + err.Error(),
		})
	}

	// Send OTP to the provided email
	_, err = utils.SendEmail(data.Email, otp)
	if err != nil {
		return c.Status(500).JSON(subadminAuthorization.LoginSubadminResDto{
			Status:  false,
			Message: "Internal server error, while sending OTP via email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(subadminAuthorization.LoginSubadminResDto{
		Status:  true,
		Message: "Successfully send 6 digit otp.",
	})
}
