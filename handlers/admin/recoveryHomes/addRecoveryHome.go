package recoveryHomesHandlers

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"recovery_homefinder_backend/database"
	recoveryHomes "recovery_homefinder_backend/dto/admin/recoveryHome"
	"recovery_homefinder_backend/entity"
	"recovery_homefinder_backend/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

// @Summary Add Recovery Homes
// @Tags recovery homes in admin pannel
// @Description Add Recovery Homes
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param recoveryHomes formData recoveryHomes.RecoveryHomesReqDto true "add details of recovery Homes"
// @Param images formData file false "recovery home images"
// @Produce json
// @Success 200 {object} recoveryHomes.RecoveryHomesResDto
// @Router /admin/add-recovery-home [post]
func AddRecoveryHomes(c *fiber.Ctx) error {

	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
		adminColl         = database.GetCollection("admin")
		data              recoveryHomes.RecoveryHomesReqDto
		recoveryHome      entity.RecoveryHomesEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Access the MultipartForm directly from the fiber.Ctx
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	// Get the file header for the "images" field from the form
	formFiles := form.File["images"]
	if len(formFiles) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "No images uploaded",
		})
	}

	longitude, err := strconv.ParseFloat(data.Longitude, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Invalid longitude format",
		})
	}

	latitude, err := strconv.ParseFloat(data.Latitude, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Invalid latitude format",
		})
	}

	var admin entity.AdminEntity
	adminFilter := bson.M{"_id": data.CreatedById}
	err = adminColl.FindOne(ctx, adminFilter).Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch contact info data: " + err.Error(),
		})
	}

	if data.BedsAvailable > data.TotalBeds {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Cannot be exceeded total beds",
		})
	}

	// Create the Recovery Homes document to be inserted into MongoDB
	recoveryHome = entity.RecoveryHomesEntity{
		Id:             primitive.NewObjectID(),
		GuestHouseName: data.GuestHouseName,
		Location: entity.Location{
			Coordinates: []float64{longitude, latitude},
			Text:        data.Address,
			Type:        "Point",
		},
		PricePerBedWeekly:           data.PricePerBedWeekly,
		EnrollmentFees:              data.EnrollmentFees,
		TotalBeds:                   data.TotalBeds,
		BedsAvailable:               data.BedsAvailable,
		Level:                       data.Level,
		MedicationAssistedTreatment: data.MedicationAssistedTreatment,
		AdaComplaint:                data.AdaComplaint,
		Gender:                      data.Gender,
		PaymentType:                 data.PaymentType,
		TransportOptions:            data.TransportOptions,
		NarrAccreditedOrCertified:   data.NarrAccreditedOrCertified,
		AdditionalDetails:           data.AdditionalDetails,
		TypeOfStructure:             data.TypeOfStructure,
		Description:                 data.Description,
		IsDeleted:                   false,
		// IsLike:                      false,
		Images:                      make([]string, 0),
		CreatedAt:                   time.Now().UTC(),
		UpdatedAt:                   time.Now().UTC(),
		CreatedBy: entity.CreatedBy{
			Id:   data.CreatedById,
			Type: "admin",
			ContactInfo: entity.ContactInfo{
				Name:        admin.ContactInfo.Name,
				Email:       admin.ContactInfo.Email,
				PhoneNumber: admin.ContactInfo.PhoneNumber,
				Url: admin.ContactInfo.Url,
				UpdatedAt:   admin.ContactInfo.UpdatedAt,
			},
		},
	}

	// Upload each image to S3 and get the S3 URLs
	for _, formFile := range formFiles {
		file, err := formFile.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.RecoveryHomesResDto{
				Status:  false,
				Message: "failed to upload image to S3: " + err.Error(),
			})
		}

		// Generate a unique filename for each image
		id := primitive.NewObjectID()
		fileName := fmt.Sprintf("recovery_home/%v-pic-%s", id.Hex(), formFile.Filename)

		// Upload the image to S3 and get the S3 URL
		imageURL, err := utils.UploadToS3(fileName, file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.RecoveryHomesResDto{
				Status:  false,
				Message: "Failed to upload image to S3: " + err.Error(),
			})
		}

		// Append the image URL to the Images field
		recoveryHome.Images = append(recoveryHome.Images, imageURL)
	}

	// Insert the Recovery Homes document into MongoDB
	_, err = recoveryHomesColl.InsertOne(ctx, recoveryHome)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.RecoveryHomesResDto{
			Status:  false,
			Message: "Failed to insert recovery home data into MongoDB: " + err.Error(),
		})
	}

	recoveryHomeRes := recoveryHomes.RecoveryHomesResDto{
		Status:  true,
		Message: "recovery home added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(recoveryHomeRes)
}
