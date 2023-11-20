package customerAuthentication

import (
	"os"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Verify OTP for social signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SocialSignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SocialSignupVerifyOtpResDto
// @Router /customer/verify-otp-for-social-signup [post]
func SocialVerifyOtpForSignup(c *fiber.Ctx) error {
	var (
		otpColl      = database.GetCollection("otp")
		customerColl = database.GetCollection("customers")
		data         customerAuth.SocialSignupVerifyOtpReqDto
		otpData      entity.OtpEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialSignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(customerAuth.SocialSignupVerifyOtpResDto{
			Status:  false,
			Message: "Entered OTP is required",
		})
	}

	// Find the user with email address from client
	err = otpColl.FindOne(ctx, bson.M{"email": data.Email}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.SocialSignupVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(customerAuth.SocialSignupVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Compare the entered OTP with the OTP from the database
	if data.EnteredOTP != otpData.Otp {

		return c.Status(400).JSON(customerAuth.SocialSignupVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	// Create the customer document to be inserted into MongoDB
	id := primitive.NewObjectID()

	// Now that OTP is verified, proceed to insert the data into the database
	customer := entity.CustomerEntity{
		Id:        id,
		Email:     data.Email,
		Name:      data.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		IsBlocked: false,
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialSignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	// create auth token
	_secret := os.Getenv("JWT_SECRET_KEY")
	// _token_exp := os.Getenv("JWT_SECRET_KEY_EXPIRE_MINUTES_COUNT")
	// t, err := utils.CreateToken(user, _secret)
	month := (time.Hour * 24) * 30
	// Create the JWT claims, which includes the user ID and expiry time
	claims := jtoken.MapClaims{
		"Id":    customer.Id,
		"email": customer.Email,
		"exp":   time.Now().Add(month * 6).Unix(),
	}
	// Create token
	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	// Generate encoded token and send it as response.
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.SocialSignupVerifyOtpResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.SocialSignupVerifyOtpResDto{
		Status:  true,
		Message: "OTP verified successfully and user data inserted",
		Token:   _token,
		Customer: customerAuth.CustomerResDto{
			Id:          customer.Id,
			Name:        customer.Name,
			Email:       customer.Email,
			Image:       customer.Image,
			PhoneNumber: customerAuth.PhoneNumber(customer.PhoneNumber),
			CreatedAt:   customer.CreatedAt,
			UpdatedAt:   customer.UpdatedAt,
		},
	})
}
