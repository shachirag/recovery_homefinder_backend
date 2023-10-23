package adminAuthentication

import (
	"os"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Verify OTP for login
// @Description Verify the entered 6 digit OTP
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.LoginVerifyOtpReqDto true "Verify 6 digit OTP and then login"
// @Produce json
// @Success 200 {object} adminAuth.LoginVerifyOtpResDto
// @Router /admin/verify-otp-for-login [post]
func VerifyOtpForLogin(c *fiber.Ctx) error {
	var (
		otpColl   = database.GetCollection("otp")
		adminColl = database.GetCollection("admin")
		data      adminAuth.LoginVerifyOtpReqDto
		otpData   entity.OtpEntity
		admin     entity.AdminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	err = utils.ValidateLoginAdminData(&data)
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Entered OTP is required",
		})
	}

	// Find the user with email address from client
	err = otpColl.FindOne(ctx, bson.M{"email": data.Email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Compare the entered OTP with the OTP from the database
	if data.EnteredOTP != otpData.Otp {

		return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	// Find the admin with the provided email
	err = adminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&admin)
	if err != nil {
		// Handle the error, e.g., admin not found or database error
		return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Admin not found or internal server error: " + err.Error(),
		})
	}

	// Checking if passwords match
	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	// create auth token
	_secret := os.Getenv("JWT_SECRET_KEY")
	// _token_exp := os.Getenv("JWT_SECRET_KEY_EXPIRE_MINUTES_COUNT")
	// t, err := utils.CreateToken(user, _secret)
	month := (time.Hour * 24) * 30
	// Create the JWT claims, which includes the user ID and expiry time
	claims := jtoken.MapClaims{
		"Id":    admin.Id,
		"email": admin.Email,
		"exp":   time.Now().Add(month * 6).Unix(),
	}
	// Create token
	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	// Generate encoded token and send it as response.
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.LoginVerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully and successfully logged in",
		Admin: adminAuth.GetAdminRes{
			Id:        admin.Id,
			Name:      admin.Name,
			Email:     admin.Name,
			Image:     admin.Image,
			CreatedAt: admin.CreatedAt,
			UpdatedAt: admin.UpdatedAt,
		},
		Token: _token,
	})
}
