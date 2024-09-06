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
)

// @Summary Verify OTP for social signup
// @Description Verify the entered 6 digit OTP
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SocialCustomerReqDto true "Verify 6 digit OTP and insert data into database"
// @Produce json
// @Success 200 {object} customerAuth.SocialCustomerResponseDto
// @Router /customer/social-signup [post]
func SocialSignupCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customers")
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

	// if data.Email != "" {
	// Check if email is not already used
	filter := bson.M{
		"email":     bson.M{"$regex": data.Email, "$options": "i"},
		"isDeleted": false,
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
			Message: "email is already in use",
		})
	}

	subadminFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}

	subadminExists, err := database.GetCollection("subadmin").CountDocuments(ctx, subadminFilter)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if subadminExists > 0 {
		return c.Status(400).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "email is already in use",
		})
	}
	// }
	//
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
		IsDeleted: false,
	}

	// Check the social login type and set the respective field
	if data.Type == "google" {
		customer.GoogleId = data.SocialId
	} else if data.Type == "apple" {
		customer.AppleId = data.SocialId
	} else {
		return c.Status(400).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: "Invalid social login type",
		})
	}

	_, err = customerColl.InsertOne(ctx, customer)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialCustomerResponseDto{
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
		return c.Status(400).JSON(customerAuth.SocialCustomerResponseDto{
			Status:  false,
			Message: "Token is not valid" + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(customerAuth.SocialCustomerResponseDto{
		Status:  true,
		Message: "success",
		Customer: customerAuth.CustomerResDto{
			Id:          customer.Id,
			Name:        customer.Name,
			Email:       customer.Email,
			Image:       customer.Image,
			GoogleId:    customer.GoogleId,
			AppleId:     customer.AppleId,
			PhoneNumber: customerAuth.PhoneNumber(customer.PhoneNumber),
			CreatedAt:   customer.CreatedAt,
			UpdatedAt:   customer.UpdatedAt,
			HasPassword: hasPassword,
			Role:        "customer",
		},
		Token: _token,
	})
}
