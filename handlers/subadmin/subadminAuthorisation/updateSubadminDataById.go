package subadminAuth

import (
	"fmt"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary Update Subadmin
// @Description Update Subadmin
// @Tags subadmin authorization
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "Subadmin ID"
// @Param subadmin formData subadminAuthorization.UpdateSubadminReqDto true "Update data of subadmin"
// @Param newSubadminImage formData file false "subadmin profile image"
// @Produce json
// @Success 200 {object} subadminAuthorization.UpdateSubadminResDto
// @Router /subadmin/update-info/{id} [put]
func UpdateSubadmin(c *fiber.Ctx) error {
	var (
		subadminColl = database.GetCollection("subadmin")
		subadmin     entity.SubadminEntity
		data         subadminAuthorization.UpdateSubadminReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Check if the admin ID is provided in the request
	subadminID := c.Params("id")
	if subadminID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "subadmin ID is missing in the request",
		})
	}

	// Find the subadmin document in MongoDB based on the provided subadmin ID
	objID, err := primitive.ObjectIDFromHex(subadminID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "Invalid subadmin ID",
		})
	}

	// Find the subadmin document in MongoDB
	filter := bson.M{"_id": objID}
	result := subadminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(subadminAuthorization.UpdateSubadminResDto{
				Status:  false,
				Message: "subadmin not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "internal server error " + err.Error(),
		})
	}

	// Decode the customer data
	err = result.Decode(&subadmin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "Failed to decode customer data: " + err.Error(),
		})
	}

	// Check if the user is blocked
	if subadmin.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	formFile, err := c.FormFile("newSubadminImage")
	var imageURL string
	if err != nil {
		imageURL = data.Image
	} else {
		// New image uploaded
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.UpdateSubadminResDto{
				Status:  false,
				Message: "Failed to open image file: " + err.Error(),
			})
		}
		defer file.Close()

		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("subadmin/%v-profilepic%s", id.Hex(), formFile.Filename)

		imageURL, err = utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.UpdateSubadminResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}
	}

	// Update the admin document with new data
	update := bson.M{
		"$set": bson.M{
			"name":      data.Name,
			"email":     data.Email,
			"image":     imageURL,
			"updatedAt": time.Now().UTC(),
		},
	}

	// Execute the update operation
	updateRes, err := subadminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "Failed to update subadmin data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "subadmin not found",
		})
	}

	// Retrieve the updated subadmin data from MongoDB
	var updatedSubadmin entity.SubadminEntity
	err = result.Decode(&updatedSubadmin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.UpdateSubadminResDto{
			Status:  false,
			Message: "Failed to decode updated subadmin data: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(subadminAuthorization.UpdateSubadminResDto{
		Status:  true,
		Message: "subadmin data updated successfully",
		Image:   imageURL,
	})
}
