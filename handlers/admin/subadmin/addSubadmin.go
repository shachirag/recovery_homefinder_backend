package subadminHandlers

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"recovery_homefinder_backend/database"
	subadmins "recovery_homefinder_backend/dto/admin/subadmin"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// @Summary add subadmin
// @Description add subadmin
// @Tags subadmin in admin pannel
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param subadmin formData subadmins.AddSubadminReqDto true "add sub admin by super admin"
// @Param subadminImage formData file false "subadmin profile image"
// @Produce json
// @Success 200 {object} subadmins.AddSubadminResDto
// @Router /admin/add-subadmin [Post]
func AddSubAdmin(c *fiber.Ctx) error {
	var (
		subadminColl = database.GetCollection("subadmin")
		data         subadmins.AddSubadminReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	filter := bson.M{
		"email": primitive.Regex{Pattern: "^" + strings.ToLower(data.Email) + "$", Options: "i"},
	}

	exists, err := subadminColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	if exists > 0 {
		return c.Status(400).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: "Email already exists",
		})
	}

	formFile, err := c.FormFile("subadminImage")
	if err != nil {
		return c.Status(500).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: ("Error While reading form file " + err.Error()),
		})
	}
	// Open the file associated with *multipart.FileHeader
	file, err := formFile.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: "Failed to open image file: " + err.Error(),
		})
	}
	defer file.Close()

	// Upload the image to S3 and get the S3 URL
	var id = primitive.NewObjectID()
	var fileName = fmt.Sprintf("subadmin/%v-profilepic.jpg", id.Hex())

	imageURL, err := utils.UploadToS3(fileName, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: "Failed to upload image to S3: " + err.Error(),
		})
	}

	// Create a byte slice of the given length
	password := make([]byte, 8)

	// Fill the byte slice with random characters from the charset
	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}

	adminPanelUrl := os.Getenv("ADMIN_PANEL_URL")
	// email := strings.ToLower(data.Email)
	email := data.Email
	// sending password om subAdmin email
	err = utils.SendPasswordTransactionalEmail(email, data.Name, string(password), adminPanelUrl)
	if err != nil {
		return c.Status(500).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	// Hash the password from client
	hashPass, err := bcrypt.GenerateFromPassword(password, 12)
	if err != nil {
		return c.Status(500).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: "Internal server error, error while hashing the password: " + err.Error(),
		})
	}

	_, err = subadminColl.InsertOne(ctx, entity.SubadminEntity{
		Id:          id,
		Name:        data.Name,
		Email:       email,
		Password:    string(hashPass),
		PhoneNumber: entity.PhoneNumber{DialCode: data.DialCode, Number: data.PhoneNumber},
		Image:       imageURL,
		IsBlocked:   false,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		ContactInfo: entity.ContactInfo{
			Name:  data.Name,
			Email: data.Email,
			PhoneNumber: entity.PhoneNumber{
				DialCode: data.DialCode, Number: data.PhoneNumber,
			},
			UpdatedAt: time.Now().UTC(),
		},
	})

	if err != nil {
		return c.Status(500).JSON(subadmins.AddSubadminResDto{
			Status:  false,
			Message: "Internal server error, error while creating subadmin: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(subadmins.AddSubadminResDto{
		Status:  true,
		Message: "Sub admin added successfully",
	})
}
