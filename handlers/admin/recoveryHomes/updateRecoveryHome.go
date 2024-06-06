package recoveryHomesHandlers

import (
	"fmt"
	"strconv"
	"time"

	recoveryHomes "recovery_homefinder_backend/dto/admin/recoveryHome"
	"recovery_homefinder_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"recovery_homefinder_backend/database"
)

// @Summary Update recovery home
// @Tags recovery homes in admin pannel
// @Description Update recovery home
// @Accept multipart/form-data
// @Param id path string true "recovery home ID"
// @Param recoveryHome formData recoveryHomes.UpdateRecoveryHomesReqDto true "update details of recovery home"
// @Param newRecoveryHomeImages formData file false "recovery home images"
// @Produce json
// @Success 200 {object} recoveryHomes.UpdateRecoveryHomesResDto
// @Router /admin/update-recovery-home/{id} [put]
func UpdateRecoveryHome(c *fiber.Ctx) error {
	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
		data              recoveryHomes.UpdateRecoveryHomesReqDto
	)

	recoveryHomeID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(recoveryHomeID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "failed to convert" + err.Error(),
		})
	}

	// Parsing the request body
	err = c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	// Access the MultipartForm directly from the fiber.Ctx
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	// Get the file header for the "images" field from the form
	formFiles := form.File["newRecoveryHomeImages"]

	// Upload each new image to S3 and get the S3 URLs
	newImageURLs := make([]string, 0)
	for _, formFile := range formFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		// Generate a unique filename for each image
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("recovery_home/%v-pic-%s", id.Hex(), formFile.Filename)

		// Upload the image to S3 and get the S3 URL
		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		newImageURLs = append(newImageURLs, imageURL)
	}

	longitude, err := strconv.ParseFloat(data.Longitude, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "Invalid longitude format",
		})
	}

	latitude, err := strconv.ParseFloat(data.Latitude, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "Invalid latitude format",
		})
	}

	if data.BedsAvailable > data.TotalBeds {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Cannot exceed total beds",
		})
	}

	// Construct the update fields map
	updateFields := bson.M{
		"guestHouseName": data.GuestHouseName,
		"location": recoveryHomes.Location{
			Coordinates: []float64{longitude, latitude},
			Type:        "Point",
			Text:        data.Address,
		},
		"pricePerBedWeekly":           data.PricePerBedWeekly,
		"enrollmentFees":              data.EnrollmentFees,
		"totalBeds":                   data.TotalBeds,
		"bedsAvailable":               data.BedsAvailable,
		"level":                       data.Level,
		"medicationAssistedTreatment": data.MedicationAssistedTreatment,
		"adaComplaint":                data.AdaComplaint,
		"gender":                      data.Gender,
		"paymentType":                 data.PaymentType,
		"transportOptions":            data.TransportOptions,
		"narrAccreditedOrCertified":   data.NarrAccreditedOrCertified,
		"additionalDetails":           data.AdditionalDetails,
		"typeOfStructure":             data.TypeOfStructure,
		"description":                 data.Description,
		"updatedAt":                   time.Now().UTC(),
	}

	// Update the updatedAt field with the current time

	updateFields["images"] = append(data.Images, newImageURLs...)
	update := bson.M{"$set": updateFields}
	updateRes, err := recoveryHomesColl.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to update recovery home data: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(recoveryHomes.UpdateRecoveryHomesResDto{
			Status:  false,
			Message: "recovery home not found",
		})
	}

	// Construct the response
	rentalCarRes := recoveryHomes.UpdateRecoveryHomesResDto{
		Status:  true,
		Message: "recovery home updated successfully",
	}

	return c.Status(fiber.StatusOK).JSON(rentalCarRes)
}
