package recoveryhomeHandlers

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/customers"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Get recovery home by ID
// @Tags recovery homes in customer pannel
// @Description Get recovery home by ID
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string true "user ID"
// @Param id path string true "recovery home ID"
// @Produce json
// @Success 200 {object} recoveryHome.RecoveryHomeRes
// @Router /customer/recovery-home/{id} [get]
func GetRecoverHomeByID(c *fiber.Ctx) error {
	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
	)

	// Get the "id" parameter from the path
	idParam := c.Params("id")

	recoveryHomeID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomeRes{
			Status:  false,
			Message: "Invalid recovery home ID",
		})
	}

	// Get the "userId" parameter from the query
	userID := c.Query("userId")
	var userObjectId primitive.ObjectID
	if userID != "" {
		userObjectId, err = primitive.ObjectIDFromHex(userID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomeRes{
				Status:  false,
				Message: "Invalid user ID",
			})
		}
	}

	// Prepare filter condition based on recoveryHomeID
	filter := bson.M{"_id": recoveryHomeID}

	// Fetch recovery home data based on the filter
	var recoverHome entity.RecoveryHomesEntity
	err = recoveryHomesColl.FindOne(ctx, filter).Decode(&recoverHome)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomeRes{
			Status:  false,
			Message: "Failed to fetch recover home data: " + err.Error(),
		})
	}

	// Check if the RecoveryHomeId and UserId match in the favourite collection
	isLike := false
	if userID != "" {
		favoriteFilter := bson.M{"userId": userObjectId, "recoveryHomeId": recoveryHomeID}
		count, err := database.GetCollection("favourite").CountDocuments(ctx, favoriteFilter)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomeRes{
				Status:  false,
				Message: "Failed to check favorite status: " + err.Error(),
			})
		}
		isLike = count > 0
	}

	// Prepare the response
	recoveryHomeRes := recoveryHome.RecoveryHomeRes{
		Status:  true,
		Message: "recovery home data fetched successfully",
		RecoveryHome: recoveryHome.RecoveryHomeResDto{
			Id:                          recoverHome.Id,
			GuestHouseName:              recoverHome.GuestHouseName,
			Location:                    recoveryHome.Location(recoverHome.Location),
			PricePerBedWeekly:           recoverHome.PricePerBedWeekly,
			EnrollmentFees:              recoverHome.EnrollmentFees,
			TotalBeds:                   recoverHome.TotalBeds,
			BedsAvailable:               recoverHome.BedsAvailable,
			AdditionalDetails:           recoverHome.AdditionalDetails,
			Description:                 recoverHome.Description,
			Images:                      recoverHome.Images,
			IsLike:                      isLike,
			Level:                       recoverHome.Level,
			MedicationAssistedTreatment: recoverHome.MedicationAssistedTreatment,
			AdaComplaint:                recoverHome.AdaComplaint,
			Gender:                      recoverHome.Gender,
			PaymentType:                 recoverHome.PaymentType,
			TransportOptions:            recoverHome.TransportOptions,
			NarrAccreditedOrCertified:   recoverHome.NarrAccreditedOrCertified,
			TypeOfStructure:             recoverHome.TypeOfStructure,
			CreatedAt:                   recoverHome.CreatedAt,
			UpdatedAt:                   recoverHome.UpdatedAt,
			ContactInfo: recoveryHome.ContactInfo{
				Name:        recoverHome.CreatedBy.ContactInfo.Name,
				Email:       recoverHome.CreatedBy.ContactInfo.Email,
				PhoneNumber: customers.PhoneNumber(recoverHome.CreatedBy.ContactInfo.PhoneNumber),
				Url:         recoverHome.CreatedBy.ContactInfo.Url,
				UpdatedAt:   recoverHome.CreatedBy.ContactInfo.UpdatedAt,
			},
		},
	}

	return c.Status(fiber.StatusOK).JSON(recoveryHomeRes)
}
