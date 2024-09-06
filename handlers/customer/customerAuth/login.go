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

// @Summary Login customer or subadmin
// @Description Login customer or subadmin
// @Tags customer authorization
// @Accept application/json
// @Param customer body customerAuth.LoginCustomerReqDto true "login customer or subadmin"
// @Produce json
// @Success 200 {object} customerAuth.LoginCustomerResDto
// @Router /customer/login [post]
func LoginCustomer(c *fiber.Ctx) error {
	var (
		customerColl = database.GetCollection("customers")
		subadminColl = database.GetCollection("subadmin")
		data         customerAuth.LoginCustomerReqDto
		customer     entity.CustomerEntity
		subadmin     entity.SubadminEntity
		role         string
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	customerFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}, "isDeleted": false}

	err = customerColl.FindOne(ctx, customerFilter).Decode(&customer)
	if err == mongo.ErrNoDocuments {
		subadminFilter := bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}
		err = subadminColl.FindOne(ctx, subadminFilter).Decode(&subadmin)
		if err == mongo.ErrNoDocuments {
			return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		} else if err != nil {
			return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "Internal server error, while getting the user: " + err.Error(),
			})
		}
		role = "subadmin"
	} else if err != nil {
		return c.Status(500).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Internal server error, while getting the user: " + err.Error(),
		})
	} else {
		role = "customer"
	}

	var password string
	if role == "customer" {
		password = customer.Password
		if customer.IsBlocked {
			return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "You are blocked by the administrator",
			})
		}
	} else {
		password = subadmin.Password
		if subadmin.IsBlocked {
			return c.Status(fiber.StatusForbidden).JSON(customerAuth.LoginCustomerResDto{
				Status:  false,
				Message: "You are blocked by the administrator",
			})
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(password), []byte(strings.TrimSpace(data.Password)))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Invalid credentials",
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	var claims jtoken.MapClaims
	if role == "customer" {
		claims = jtoken.MapClaims{
			"Id":    customer.Id,
			"email": customer.Email,
			"role":  role,
			"exp":   time.Now().Add(month * 6).Unix(),
		}
	} else {
		claims = jtoken.MapClaims{
			"Id":    subadmin.Id,
			"email": subadmin.Email,
			"role":  role,
			"exp":   time.Now().Add(month * 6).Unix(),
		}
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(customerAuth.LoginCustomerResDto{
			Status:  false,
			Message: "Token is not valid: " + err.Error(),
		})
	}

	var hasPassword bool
	if customer.Password == "" {
		hasPassword = false
	} else {
		hasPassword = true
	}
	if role == "customer" {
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
	} else {
		return c.Status(200).JSON(customerAuth.LoginCustomerResDto{
			Status:  true,
			Message: "Successfully logged in.",
			Customer: &customerAuth.CustomerResDto{
				Id:          subadmin.Id,
				Name:        subadmin.Name,
				Email:       subadmin.Email,
				Image:       subadmin.Image,
				PhoneNumber: customerAuth.PhoneNumber(subadmin.PhoneNumber),
				CreatedAt:   subadmin.CreatedAt,
				UpdatedAt:   subadmin.UpdatedAt,
				HasPassword: subadmin.Password != "",
				Role:        "subadmin",
			},
			Token: _token,
		})
	}
}
