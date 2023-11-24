package recoveryHomesHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHomes "recovery_homefinder_backend/dto/admin/recoveryHome"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Get recovery home by ID
// @Tags recovery homes in admin pannel
// @Description Get recovery home by ID
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "recovery home ID"
// @Produce json
// @Success 200 {object} recoveryHomes.GetRecoveryHomeRes
// @Router /admin/get-recovery-home/{id} [get]
func GetRecoveryHomeByID(c *fiber.Ctx) error {
	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
	)

	// Get the "id" parameter from the path
	idParam := c.Params("id")
	recoveryHomeID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.GetRecoveryHomeRes{
			Status:  false,
			Message: "Invalid recovery home ID",
		})
	}

	// Prepare filter condition based on recoveryHomeID
	filter := bson.M{"_id": recoveryHomeID}

	// Fetch recovery home data based on the filter
	var recoveryHome entity.RecoveryHomesEntity
	err = recoveryHomesColl.FindOne(ctx, filter).Decode(&recoveryHome)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.GetRecoveryHomeRes{
			Status:  false,
			Message: "Failed to fetch recover home data: " + err.Error(),
		})
	}

	// Prepare the response
	recoveryHomeRes := recoveryHomes.GetRecoveryHomeRes{
		Status:  true,
		Message: "recovery home data fetched successfully",
		RecoveryHome: recoveryHomes.GetRecoveryHomeResDto{
			Id:                          recoveryHome.Id,
			GuestHouseName:              recoveryHome.GuestHouseName,
			Location:                    recoveryHomes.Location(recoveryHome.Location),
			PricePerBedWeekly:           recoveryHome.PricePerBedWeekly,
			EnrollmentFees:              recoveryHome.EnrollmentFees,
			TotalBeds:                   recoveryHome.TotalBeds,
			BedsAvailable:               recoveryHome.BedsAvailable,
			Level:                       recoveryHome.Level,
			MedicationAssistedTreatment: recoveryHome.MedicationAssistedTreatment,
			AdaComplaint:                recoveryHome.AdaComplaint,
			Gender:                      recoveryHome.Gender,
			PaymentType:                 recoveryHome.PaymentType,
			TransportOptions:            recoveryHome.TransportOptions,
			NarrAccreditedOrCertified:   recoveryHome.NarrAccreditedOrCertified,
			AdditionalDetails:           recoveryHome.AdditionalDetails,
			Description:                 recoveryHome.Description,
			TypeOfStructure:             recoveryHome.TypeOfStructure,
			Images:                      recoveryHome.Images,
			CreatedBy:                   recoveryHome.CreatedBy.Type, // Images:                      []string{},
		},
	}

	// // Add the first image if it exists
	// if len(recoveryHome.Images) > 0 {
	// 	recoveryHomeRes.RecoveryHome.Images = append(recoveryHomeRes.RecoveryHome.Images, recoveryHome.Images[0])
	// }

	return c.Status(fiber.StatusOK).JSON(recoveryHomeRes)
}
