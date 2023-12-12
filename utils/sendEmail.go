package utils

// import (
// 	"context"
// 	"recovery_homefinder_backend/database"

// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/service/ses"
// 	"github.com/aws/aws-sdk-go-v2/service/ses/types"
// )

// var subject2 = aws.String("OTP to Reset Your Password")

// func SendEmail(to string, link string) (*ses.SendEmailOutput, error) {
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
// 					Data:    OtpEmailBodyHtml(link),
// 					Charset: charSet,
// 				},
// 				Text: &types.Content{
// 					Data:    OtpEmailBodyText(link),
// 					Charset: charSet,
// 				},
// 			},
// 			Subject: &types.Content{
// 				Data:    subject2,
// 				Charset: charSet,
// 			},
// 		},
// 		Source: sender,
// 	}

// 	return sesClient.SendEmail(context.Background(), input)
// }
