package contactInfoHandlers

import (
	"context"
	"recovery_homefinder_backend/database"
	contactInfos "recovery_homefinder_backend/dto/admin/contactInfo"
	"recovery_homefinder_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update contact info in admin panel
// @Description Update contact info in admin panel
// @Tags contactInfo in admin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "contact info ID"
// @Param contactInfo body contactInfos.UpdateContactInfoReqDto true "Update details of contact info"
// @Produce json
// @Success 200 {object} contactInfos.UpdateContactInfoResDto
// @Router /admin/update-contact-info/{id} [put]
func UpdateContactInfo(c *fiber.Ctx) error {

	var (
		adminColl = database.GetCollection("admin")
		data      contactInfos.UpdateContactInfoReqDto
		ctx       = context.Background()
	)

	// Get the contactInfoID from the URL parameter
	contactInfoID := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(contactInfoID)

	if err != nil {
		return c.Status(400).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "invalid objectId ",
		})
	}

	// Parsing the request body
	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Create the contactInfo update data to be updated in MongoDB
	updateData := bson.M{
		"$set": bson.M{
			"contactInfo": bson.M{
				"name":  data.Name,
				"email": data.Email,
				"phoneNumber": bson.M{
					"dialCode": data.DialCode,
					"number":   data.PhoneNumber,
				},
				"updatedAt": time.Now().UTC(),
			},
		},
	}

	// Update the vacation expert document in MongoDB
	updateRes, err := adminColl.UpdateOne(ctx, bson.M{"_id": objId}, updateData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "Failed to update contactInfo in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "contactInfo not found",
		})
	}

	// Fetch the updated contactInfo from MongoDB
	var adminEntity entity.AdminEntity
	err = adminColl.FindOne(ctx, bson.M{"_id": objId}).Decode(&adminEntity)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "Failed to fetch updated contactInfo from MongoDB: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(contactInfos.UpdateContactInfoResDto{
		Status:  true,
		Message: "contactInfo data updated successfully",
	})
}
