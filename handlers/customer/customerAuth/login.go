package customerAuthentication

import (
	"context"
	"os"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Login customer
// @Description Login customer
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.LoginCustomerReqDto true "login customer"
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customer/login [post]
func LoginCustomer(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("customers")
		data         customerAuth.LoginCustomerReqDto
		customer     entity.CustomerEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{"email": data.Email, "isDeleted": false}

	// Find the user with email address from client
	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err != nil {
		// Check if there is no documents found error
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	}

	// Check if the customer is nil
	if &customer == nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Customer not found",
		})
	}

	// Check if the customer has logged in using social media IDs
	if (customer.GoogleId != "" || customer.AppleId != "") && customer.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "You have previously logged in using a social ID. Please use the respective social ID for login.",
		})
	}

	// Ensure customer is not nil before accessing IsBlocked
	if customer.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	// Checking if passwords match
	err = bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials",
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

	return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
		Status:  true,
		Message: "Successfully logged in.",
		Customer: &customerAuth.CustomerResDto{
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
		},
		Token: _token,
	})
}
