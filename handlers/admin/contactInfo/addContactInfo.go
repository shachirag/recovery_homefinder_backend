package contactInfoHandlers

import (
	"context"
	"recovery_homefinder_backend/database"
	contactInfos "recovery_homefinder_backend/dto/admin/contactInfo"
	"recovery_homefinder_backend/entity"

	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary add contact info
// @Description add contact info
// @Tags contactInfo in admin pannel
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param contactInfo body contactInfos.AddContactInfoReqDto true "add contact info"
// @Produce json
// @Success 200 {object} contactInfos.AddContactInfoResDto
// @Router /admin/add-contact-info [Post]
func AddContactInfo(c *fiber.Ctx) error {
	var (
		contactInfoColl = database.GetCollection("contactInfo")
		data            contactInfos.AddContactInfoReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(contactInfos.AddContactInfoResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Check if email is not already used
	filter := bson.M{
		"email": strings.ToLower(data.Email),
	}

	exists, err := contactInfoColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(500).JSON(contactInfos.AddContactInfoResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	if exists > 0 {
		return c.Status(400).JSON(contactInfos.AddContactInfoResDto{
			Status:  false,
			Message: "Email is already in use",
		})
	}

	var id = primitive.NewObjectID()

	_, err = contactInfoColl.InsertOne(ctx, entity.ContactInfoEntity{
		Id:          id,
		Name:        data.Name,
		Email:       data.Email,
		PhoneNumber: entity.PhoneNumber{DialCode: data.DialCode, Number: data.PhoneNumber},
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	})

	if err != nil {
		return c.Status(500).JSON(contactInfos.AddContactInfoResDto{
			Status:  false,
			Message: "Internal server error, error while creating contact info: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(contactInfos.AddContactInfoResDto{
		Status:  true,
		Message: "contact info added successfully",
	})
}
