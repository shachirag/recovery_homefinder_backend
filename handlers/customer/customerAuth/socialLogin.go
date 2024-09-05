package customerAuthentication

import (
	"os"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/customer/customerAuth"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Social Login customer
// @Description Social Login customer
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.SocialLoginCustomerReqDto true "login customer"
// @Produce json
// @Success 200 {object} customerAuth.SocialLoginCustomerResDto
// @Router /customer/social-login [post]
func SocialLoginCustomer(c *fiber.Ctx) error {

	var (
		customerColl = database.GetCollection("customers")
		data         customerAuth.SocialLoginCustomerReqDto
		customer     *entity.CustomerEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Error handling
	err = utils.ValidateSocialId(&data)
	if err != nil {
		return c.Status(400).JSON(customerAuth.SocialLoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	var filter = bson.M{}

	// Check the social login type and set the filter accordingly
	if data.Type == "apple" {
		filter = bson.M{"appleId": data.SocialId, "isDeleted": false}
	} else if data.Type == "google" {
		filter = bson.M{"googleId": data.SocialId, "isDeleted": false}
	} else {
		return c.Status(400).JSON(customerAuth.SocialLoginCustomerResDto{
			Status:  false,
			Message: "Invalid social login type",
		})
	}

	// Find the user with email address from client
	err = customerColl.FindOne(ctx, filter).Decode(&customer)
	if err != nil {
		// If SocialId doesn't match and Email is available
		if data.Email != "" {
			filter = bson.M{"email": smallEmail, "isDeleted": false}
			err = customerColl.FindOne(ctx, filter).Decode(&customer)
			if err != nil {
				if err == mongo.ErrNoDocuments {
					return c.Status(400).JSON(customerAuth.SocialLoginCustomerResDto{
						Status:  false,
						Message: "email not found",
					})
				}
				return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
					Status:  false,
					Message: "Internal server error, while getting the user: " + err.Error(),
				})
			}

		} else {
			return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
				Status:  false,
				Message: "Customer not found",
			})
		}
	}

	// Ensure customer is not nil before accessing IsBlocked
	if customer.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(customerAuth.SocialLoginCustomerResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	if customer != nil {
		update := bson.M{}
		isUpdate := false
		if customer.Email == "" && data.Email != "" {
			update["email"] = smallEmail
			isUpdate = true
		}
		if customer.AppleId == "" && data.Type == "apple" {
			update["appleId"] = data.SocialId
			isUpdate = true
		}
		if customer.GoogleId == "" && data.Type == "google" {
			update["googleId"] = data.SocialId
			isUpdate = true
		}

		if isUpdate {
			_, err = customerColl.UpdateOne(ctx, bson.M{"_id": customer.Id}, bson.M{"$set": update})
			if err != nil {
				return c.Status(500).JSON(customerAuth.SocialLoginCustomerResDto{
					Status:  false,
					Message: "Error updating data: " + err.Error(),
				})
			}
		}
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
	}

	// if customer != nil && customer.IsBlocked {
	// 	return c.Status(fiber.StatusForbidden).JSON(customerAuth.SocialLoginCustomerResDto{
	// 		Status:  false,
	// 		Message: "You are blocked by the administrator",
	// 	})
	// }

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
			Role:        "customer",
		},
		Token: _token,
	})
}
