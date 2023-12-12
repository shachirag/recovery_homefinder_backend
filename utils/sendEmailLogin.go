package utils

// import (
// 	"context"
// 	"recovery_homefinder_backend/database"

// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/service/ses"
// 	"github.com/aws/aws-sdk-go-v2/service/ses/types"
// )

// var subject3 = aws.String("OTP for Login")

// func SendEmailForLogin(to string, link string) (*ses.SendEmailOutput, error) {
// 	sesClient := database.GetSesClient()

// 	input := &ses.SendEmailInput{
// 		Destination: &types.Destination{
// 			ToAddresses: []string{
// 				"recoveryHomefinder@yopmail.com",
// 			},
// 		},
// 		Message: &types.Message{
// 			Body: &types.Body{
// 				Html: &types.Content{
// 					Data:    OtpEmailLoginBodyHtml(link),
// 					Charset: charSet,
// 				},
// 				Text: &types.Content{
// 					Data:    OtpEmailLoginBodyText(link),
// 					Charset: charSet,
// 				},
// 			},
// 			Subject: &types.Content{
// 				Data:    subject3,
// 				Charset: charSet,
// 			},
// 		},
// 		Source: sender,
// 	}

// 	return sesClient.SendEmail(context.Background(), input)
// }
