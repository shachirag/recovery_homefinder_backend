package contactInfo

import (
	"context"
	"recovery_homefinder_backend/database"
	contactInfo "recovery_homefinder_backend/dto/subadmin/contactInfo"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Fetch contactInfo By ID
// @Description Fetch contactInfo By ID
// @Tags contactInfo in subadmin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "contactInfo ID"
// @Produce json
// @Success 200 {object} contactInfos.GetContactInfosResDto
// @Router /subadmin/get-contact-info/{id} [get]
func FetchContactInfoById(c *fiber.Ctx) error {
	var ctx = context.Background()
	// Get the contactInfoId from the URL parameter
	contactInfoId := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(contactInfoId)

	if err != nil {
		return c.Status(400).JSON(contactInfo.GetContactInfosResDto{
			Status:  false,
			Message: "invalid objectId " + err.Error(),
		})

	}

	// Get the contactInfo collection
	subadminColl := database.GetCollection("subadmin")

	// Find the subadminEntity by ID
	var subadminEntity entity.SubadminEntity
	err = subadminColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&subadminEntity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(contactInfo.GetContactInfosResDto{
				Status:  false,
				Message: "contactInfo not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfo.GetContactInfosResDto{
			Status:  false,
			Message: "Failed to fetch contactInfo from MongoDB: " + err.Error(),
		})
	}

	if subadminEntity.IsBlocked {
		return c.Status(fiber.StatusUnauthorized).JSON(contactInfo.GetContactInfosResDto{
			Status:  false,
			Message: "You are blocked by administrator",
		})
	}

	// Convert contactInfo to the response model (contactInfoRes)
	contactInfoRes := contactInfo.ContactInfoRes{
		Id:          subadminEntity.Id,
		Name:        subadminEntity.ContactInfo.Name,
		Email:       subadminEntity.ContactInfo.Email,
		PhoneNumber: contactInfo.PhoneNumber(subadminEntity.ContactInfo.PhoneNumber),
		Url:   subadminEntity.ContactInfo.Url,
		UpdatedAt:   subadminEntity.ContactInfo.UpdatedAt,
	}

	return c.Status(fiber.StatusOK).JSON(contactInfo.GetContactInfosResDto{
		Status:      true,
		Message:     "contactInfo data retrieved successfully",
		ContactInfo: &contactInfoRes,
	})
}
