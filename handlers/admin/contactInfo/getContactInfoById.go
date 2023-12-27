package contactInfoHandlers

import (
	"context"
	"recovery_homefinder_backend/database"
	contactInfos "recovery_homefinder_backend/dto/admin/contactInfo"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch contactInfo By ID
// @Description Fetch contactInfo By ID
// @Tags contactInfo in admin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "contactInfo ID"
// @Produce json
// @Success 200 {object} contactInfos.GetContactInfosResDto
// @Router /admin/get-contact-info/{id} [get]
func FetchContactInfoById(c *fiber.Ctx) error {
	// Get the contactInfoId from the URL parameter
	var ctx = context.Background()
	adminId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(adminId)

	if err != nil {
		return c.Status(400).JSON(contactInfos.GetContactInfosResDto{
			Status:  false,
			Message: "invalid objectId " + err.Error(),
		})

	}

	// Get the contactInfo collection
	adminColl := database.GetCollection("admin")

	// Find the contactInfo by ID
	var admin entity.AdminEntity
	err = adminColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&admin)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(contactInfos.GetContactInfosResDto{
				Status:  false,
				Message: "contactInfo not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfos.GetContactInfosResDto{
			Status:  false,
			Message: "Failed to fetch contactInfo from MongoDB: " + err.Error(),
		})
	}

	// Convert contactInfo to the response model (contactInfoRes)
	contactInfoRes := contactInfos.ContactInfoRes{
		Name:        admin.ContactInfo.Name,
		Email:       admin.ContactInfo.Email,
		PhoneNumber: contactInfos.PhoneNumber(admin.ContactInfo.PhoneNumber),
		Url: admin.ContactInfo.Url,
		UpdatedAt:   admin.ContactInfo.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(contactInfos.GetContactInfosResDto{
		Status:      true,
		Message:     "contactInfo data retrieved successfully",
		ContactInfo: contactInfoRes,
	})
}
