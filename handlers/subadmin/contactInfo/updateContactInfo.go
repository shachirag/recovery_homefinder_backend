package contactInfo

import (
	"context"
	"recovery_homefinder_backend/database"
	contactInfo "recovery_homefinder_backend/dto/subadmin/contactInfo"
	"recovery_homefinder_backend/entity"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update contact info in subadmin panel
// @Description Update contact info in subadmin panel
// @Tags contactInfo in subadmin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "contact info ID"
// @Param contactInfo body contactInfos.UpdateContactInfoReqDto true "Update details of contact info"
// @Produce json
// @Success 200 {object} contactInfos.UpdateContactInfoResDto
// @Router /subadmin/update-contact-info/{id} [put]
func UpdateContactInfo(c *fiber.Ctx) error {

	var (
		subadminColl     = database.GetCollection("subadmin")
		recoveryHomeColl = database.GetCollection("recoveryHomes")
		data             contactInfo.UpdateContactInfoReqDto
		ctx              = context.Background()
	)

	// Get the contactInfoID from the URL parameter
	contactInfoID := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(contactInfoID)

	if err != nil {
		return c.Status(400).JSON(contactInfo.UpdateContactInfoResDto{
			Status:  false,
			Message: "invalid objectId ",
		})
	}

	// Parsing the request body
	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(contactInfo.UpdateContactInfoResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	smallEmail := strings.ToLower(data.Email)

	filter := bson.M{"_id": objId}

	// Fetch the updated contactInfo from MongoDB
	result := subadminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(contactInfo.UpdateContactInfoResDto{
				Status:  false,
				Message: "contact info not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfo.UpdateContactInfoResDto{
			Status:  false,
			Message: "Internal server error " + err.Error(),
		})
	}

	// Start a session for the transaction
	session, err := database.GetMongoClient().StartSession()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfo.UpdateContactInfoResDto{
			Status:  false,
			Message: "Failed to start session",
		})
	}
	defer session.EndSession(ctx)

	// Define the transaction callback
	callback := func(sessCtx mongo.SessionContext) (interface{}, error) {

		var subadminEntity entity.SubadminEntity
		err = result.Decode(&subadminEntity)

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
		updateRes, err := subadminColl.UpdateOne(sessCtx, filter, updateData)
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
		return c.Status(fiber.StatusInternalServerError).JSON(contactInfo.UpdateContactInfoResDto{
			Status:  false,
			Message: "Failed to update contact info data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(contactInfo.UpdateContactInfoResDto{
		Status:  true,
		Message: "contactInfo updated successfully",
	})
}
