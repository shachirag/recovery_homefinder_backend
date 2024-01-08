package utils

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var subject6 = "OTP for Signup"

func SendSignupTransactionalEmail(to string, otp string) error {
	from := mail.NewEmail("Recovery Homefinder", "mail@recoveryhomefinder.com ")
	subject := subject6
	toEmail := mail.NewEmail("Recipient", to)
	plainTextContent := fmt.Sprintf("Use this OTP for Signup: %s", otp)
	htmlContent := GeneratePasswordSignupBodyEmail(otp)

	message := mail.NewSingleEmail(from, subject, toEmail, plainTextContent, htmlContent)
	client := sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY"))

	_, err := client.Send(message)
	if err != nil {
		log.Println(err)
		return err
	}

	// fmt.Println(response.StatusCode)
	// fmt.Println(response.Body)
	// fmt.Println(response.Headers)

	return nil
}

// GeneratePasswordResetEmail generates an HTML email body for password reset with CSS
func GeneratePasswordSignupBodyEmail(otp string) string {
	htmlContent := `<!DOCTYPE html>
	<html lang="en">
	
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<title></title>
		<style>
			body {
				font-family: Arial, sans-serif;
				line-height: 1.6;
				margin: 0;
				padding: 0;
			}
	
			table {
				width: 100%;
				max-width: 600px;
				margin: 0 auto;
			}
	
			th,
			td {
				padding: 10px;
				text-align: left;
				border-bottom: 1px solid #ddd;
			}
	
			th {
				background-color: #4CAF50;
				color: white;
			}
		</style>
	</head>
	
	<body>
		<table>
			<tr>
			<th colspan="2" style="text-align: left; padding: 15px; background-color: #fff; color: white;">
			<a href="#" style="display: flex; font-size: 16px; color: #333; text-decoration:none;"><img src="[App_Url]/homeFinderLogo/recoveryHomefinderLogo.png" alt="recoveryHome" style="width:100px;"><span style="dislay:Inline-block; padding-top:20px;">recoveryHome</span></a>
		</th>
			</tr>
			<tr>
				<td style="border: none;">
					<h2>Welcome to Recovery Home Finder - Confirm Your Registration</h2>
				</td>
			</tr>
			<tr>
				<td colspan="2" style="padding: 15px;">
					<p>Dear User,</p>
					<p>Thank you for choosing Recovery Home Finder for your rental needs. We're excited to have you with us!
						To complete your registration, please follow these simple steps:
					</p>
					<p><b>1. Enter the OTP Code:</b><br>
					<ul>
						<li>Use the following OTP code to finalize your registration: <b>[OTP]</b></li>
					</ul>
					</p>
					<p><b>2. Complete Your Profile:</b><br>
					<ul>
						<li>After entering the OTP, you'll be directed to your Recovery Home Finder profile</li>
						<li>Take a moment to provide the necessary details to enhance your experience on our platform.</li>
					</ul>
					</p>
					<p>If you have any questions or need assistance, please don't hesitate to contact our support team at
					Support@recoveryhomefinder.com.
						Thank you for choosing Recovery Home Finder. We look forward to helping you find your ideal home.
						Best regards, The Recovery Home Finder Team </p>
				</td>
			</tr>
			<tr>
				<td colspan="2" style="text-align: center; padding: 15px; background-color: #f4f4f4;">
					<p>This is a notification email from <b>Recovery Home Finder Team</b>. Please do not reply to this email.</p>
				</td>
			</tr>
		</table>
	</body>
	
	</html>
	`
	htmlContent = strings.ReplaceAll(htmlContent, "[App_Url]", os.Getenv("S3_BUCKET_URL"))
	htmlContent = strings.ReplaceAll(htmlContent, "[OTP]", otp)
	return htmlContent
}
