package adminAuthentication

import (
	"context"
	"os"
	"recovery_homefinder_backend/database"
	adminAuth "recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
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
func LoginAdminSubadminNew(c *fiber.Ctx) error {
	var (
		adminColl    = database.GetCollection("admin")
		subadminColl = database.GetCollection("subadmin")
		data         adminAuth.LoginAdminReqDto
		admin        entity.AdminEntity
		subadmin     entity.SubadminEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	// email := data.Email
	// Find the user with email address in admin collection
	err = adminColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}).Decode(&admin)
	role := ""
	if err != nil {
		// If not found in admin collection, check subadmin collection
		err = subadminColl.FindOne(ctx, bson.M{"email": bson.M{"$regex": data.Email, "$options": "i"}}).Decode(&subadmin)
		if err != nil {
			// Check if there is no documents found error in both collections
			if err == mongo.ErrNoDocuments {
				return c.Status(404).JSON(adminAuth.LoginAdminResDto{
					Status:  false,
					Message: "Email does not exists",
				})
			}

			return c.Status(500).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Internal server error while getting the admin/subadmin: " + err.Error(),
			})
		}
		role = "subadmin"
	} else {
		role = "admin"
	}

	if subadmin.Id != primitive.NilObjectID {
		// Check if it's a subadmin account
		if subadmin.IsBlocked {
			return c.Status(fiber.StatusUnauthorized).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "You are blocked by the administrator",
			})
		}

		// Checking if passwords match for subadmin
		err = bcrypt.CompareHashAndPassword([]byte(subadmin.Password), []byte(strings.TrimSpace(data.Password)))
		if err != nil {
			return c.Status(400).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

		// Rest of the subadmin authentication logic...
	} else if admin.Id != primitive.NilObjectID {
		// Check if it's an admin account

		// Checking if passwords match for admin
		err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(strings.TrimSpace(data.Password)))
		if err != nil {
			return c.Status(400).JSON(adminAuth.LoginAdminResDto{
				Status:  false,
				Message: "Invalid credentials",
			})
		}

	} else {
		// Handle scenario where neither admin nor subadmin is found for provided email
		return c.Status(404).JSON(adminAuth.LoginAdminResDto{
			Status:  false,
			Message: "No admin or subadmin found with the provided email",
		})
	}

	// Create the JWT claims, which includes the user ID and expiry time
	claims := jtoken.MapClaims{}
	// Define month as a time.Duration
	var month time.Duration = (time.Hour * 24 * 30)
	if role == "admin" {
		claims = jtoken.MapClaims{
			"Id":    admin.Id,
			"email": admin.Email,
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

	// Create auth token
	_secret := os.Getenv("JWT_SECRET_KEY")

	// Create token
	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)

	// Generate encoded token and send it as a response
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(400).JSON(adminAuth.LoginVerifyOtpResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Based on the role, construct the response accordingly
	var responseData adminAuth.LoginVerifyOtpResDto

	switch role {
	case "admin":
		responseData = adminAuth.LoginVerifyOtpResDto{
			Status:  true,
			Message: "OTP verified successfully and successfully logged in",
			Data: &adminAuth.GetAdminRes{
				Id:        admin.Id,
				Name:      admin.Name,
				Email:     admin.Email,
				Image:     admin.Image,
				CreatedAt: admin.CreatedAt,
				UpdatedAt: admin.UpdatedAt,
				Role:      role,
			},
			Token: _token,
		}
	case "subadmin":
		responseData = adminAuth.LoginVerifyOtpResDto{
			Status:  true,
			Message: "Successfully logged in",
			Data: &adminAuth.GetAdminRes{
				Id:        subadmin.Id,
				Name:      subadmin.Name,
				Email:     subadmin.Email,
				Image:     subadmin.Image,
				CreatedAt: subadmin.CreatedAt,
				UpdatedAt: subadmin.UpdatedAt,
				Role:      role,
			},
			Token: _token,
		}
	}

	return c.Status(200).JSON(responseData)
}
