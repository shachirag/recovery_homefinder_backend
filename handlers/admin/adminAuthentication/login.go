package adminAuthentication

import (
	"context"
	"os"
	"recovery_homefinder_backend/database"
	adminAuth "recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Login Admin
// @Description Login Admin
// @Tags admin authorization
// @Accept application/json
// @Param admin body adminAuth.LoginAdminReqDto true "login admin"
// @Produce json
// @Success 200 {object} adminAuth.LoginAdminResDto
// @Router /admin/login [post]
func LoginAdmin(c *fiber.Ctx) error {
	var (
		adminColl = database.GetCollection("admin")
		data      adminAuth.LoginAdminReqDto
		admin     entity.AdminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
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

	// Find the user with email address from client
	err = adminColl.FindOne(ctx, bson.M{"email": data.Email}).Decode(&admin)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Generate a 6-digit OTP
	otp := utils.Generate6DigitOtp()

	// Send OTP to the provided email
	_, err = utils.SendEmail(data.Email, otp)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Internal server error, while sending OTP via email: " + err.Error(),
		})
	}

	// Checking if passwords match
	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	// create auth token
	_secret := os.Getenv("JWT_SECRET_KEY")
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
		return c.Status(400).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(adminAuth.LoginAdminResDto{
		Status:  true,
		Message: "Successfully logged in.",
		Admin: adminAuth.AdminResDto{
			Id:        admin.Id,
			Name:      admin.Name,
			Email:     admin.Email,
			Image:     admin.Image,
			CreatedAt: admin.CreatedAt,
			UpdatedAt: admin.UpdatedAt,
		},
		Token: _token,
	})
}
