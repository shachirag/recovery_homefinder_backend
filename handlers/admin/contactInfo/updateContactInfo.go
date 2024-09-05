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
	"go.mongodb.org/mongo-driver/mongo"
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
		adminColl        = database.GetCollection("admin")
		recoveryHomeColl = database.GetCollection("recoveryHomes")
		data             contactInfos.UpdateContactInfoReqDto
		ctx              = context.Background()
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

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"_id": objId}
	// Fetch the updated contactInfo from MongoDB

	result := adminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(contactInfos.UpdateContactInfoResDto{
				Status:  false,
				Message: "contact info not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "Internal server error " + err.Error(),
		})
	}

	// Start a session for the transaction
	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	// Define the transaction callback
	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		var adminEntity entity.AdminEntity
		err = result.Decode(&adminEntity)

		// Create the contactInfo update data to be updated in MongoDB
		updateData := bson.M{
			"$set": bson.M{
				"contactInfo": bson.M{
					"name":  data.Name,
					"email": smallEmail,
					"phoneNumber": bson.M{
						"dialCode": data.DialCode,
						"number":   data.PhoneNumber,
					},
					"url":       data.Url,
					"updatedAt": time.Now().UTC(),
				},
			},
		}

		// Execute the update operation for customers
		updateRes, err := adminColl.UpdateOne(sessCtx, filter, updateData)
		if err != nil {
			return nil, err
		}

		if updateRes.MatchedCount == 0 {
			return nil, mongo.ErrNoDocuments
		}

		// Update subadmin data in the "recoveryHomes" collection
		contactInfoFilter := bson.M{"createdBy.id": objId}
		contactInfoUpdate := bson.M{
			"$set": bson.M{
				"createdBy.contactInfo.name":  data.Name,
				"createdBy.contactInfo.email": smallEmail,
				"createdBy.contactInfo.phoneNumber": bson.M{
					"dialCode": data.DialCode,
					"number":   data.PhoneNumber,
				},
				"createdBy.contactInfo.url":       data.Url,
				"createdBy.contactInfo.updatedAt": time.Now().UTC(),
			},
		}

		_, _ = recoveryHomeColl.UpdateMany(sessCtx, contactInfoFilter, contactInfoUpdate)

		if err != nil {
			return nil, err
		}

		return nil, nil
	}

	// Execute the transaction using WithTransaction
	_, err = session.WithTransaction(ctx, callback)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfos.UpdateContactInfoResDto{
			Status:  false,
			Message: "Failed to update contact info data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(contactInfos.UpdateContactInfoResDto{
		Status:  true,
		Message: "contactInfo updated successfully",
	})
}
