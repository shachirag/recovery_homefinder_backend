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
	"golang.org/x/crypto/bcrypt"
)

// @Summary Verify OTP for signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SignupVerifyOtpReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SignupVerifyOtpResDto
// @Router /customer/verify-otp-for-signup [post]
func VerifyOtpForSignup(c *fiber.Ctx) error {
	var (
		otpColl      = database.GetCollection("otp")
		customerColl = database.GetCollection("customers")
		data         customerAuth.SignupVerifyOtpReqDto
		otpData      entity.OtpEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	if data.EnteredOTP == "" {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Entered OTP is required",
		})
	}

	// Find the user with email address from client
	err = otpColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}, options.FindOne().SetSort(bson.M{"createdAt": -1})).Decode(&otpData)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
				Status:  false,
				Message: "Invalid OTP",
			})
		}

		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Compare the entered OTP with the OTP from the database
	if data.EnteredOTP != otpData.Otp {

		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Invalid OTP",
		})
	}

	// Hash the password using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to hash the password: " + err.Error(),
		})
	}

	// Check if email is not already used
	filter := bson.M{
		"email":     bson.M{"$regex": data.Email, "$options": "i"},
		"isDeleted": false,
	}

	exists, err := customerColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if exists > 0 {
		return c.Status(400).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	// Create the customer document to be inserted into MongoDB
	id := primitive.NewObjectID()

	// Now that OTP is verified, proceed to insert the data into the database
	customer := entity.CustomerEntity{
		Id:    id,
		Name:  data.Name,
		Email: data.Email,
		PhoneNumber: entity.PhoneNumber{
			DialCode: data.DialCode,
			Number:   data.PhoneNumber,
		},
		Password:  string(hashedPassword),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		IsBlocked: false,
		IsDeleted: false,
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SignupVerifyOtpResDto{
			Status:  false,
			Message: "Failed to insert user data: " + err.Error(),
		})
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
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
		"role":  "user",
		"exp":   time.Now().Add(month * 6).Unix(),
	}
	// Create token
	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	// Generate encoded token and send it as response.
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(200).JSON(customerAuth.SignupVerifyOtpResDto{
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
			HasPassword: hasPassword,
			Role:        "customer",
		},
	})
}
