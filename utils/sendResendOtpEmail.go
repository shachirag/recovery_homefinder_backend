package utils

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var subject8 = "Resend Otp"

func SendResendOtpTransactionalEmail(to string, otp string) error {
	from := mail.NewEmail("Recovery Homefinder", "mail@recoveryhomefinder.com ")
	subject := subject8
	toEmail := mail.NewEmail("Recipient", to)
	plainTextContent := fmt.Sprintf("Use this Password for Login: %s", otp)
	htmlContent := GenerateResendOtpBodyEmail(to, otp)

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
func GenerateResendOtpBodyEmail(email string, otp string) string {
	htmlContent := `
	<!DOCTYPE html>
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
                <h2>Resending One-Time Password (OTP) for Your Recovery Home Finder Account</h2>
            </td>
        </tr>
        <tr>
            <td colspan="2" style="padding: 15px;">
                <p></p>
                <p>We trust this message finds you in good health. It appears that you recently tried to access your
                    Recovery Home Finder account but may not have received the One-Time Password (OTP) required to
                    complete the login process.
                </p>
                <p>For your security, we are issuing a new OTP for authentication:</p>
                <p><b>Your OTP:</b> [Insert OTP Code]
                </p>
                <p>Should you not have initiated this request or encounter persistent difficulties, we urge
                    you to reach out to our support team promptly at Support@recoveryhomefinder.com</p>
                <p>We appreciate your cooperation in maintaining the security of your Recovery Home Finder account.
                    Best regards, </p>
            </td>
        </tr>
        <tr>
            <td colspan="2" style="text-align: center; padding: 15px; background-color: #f4f4f4;">
                <p>This is a notification email from <b>Recovery Home Finder Team</b>. Please do not reply to this
                    email.</p>
            </td>
        </tr>
    </table>
</body>

</html>`
	htmlContent = strings.ReplaceAll(htmlContent, "[Insert OTP Code]", otp)
	htmlContent = strings.ReplaceAll(htmlContent, "[App_Url]", os.Getenv("S3_BUCKET_URL"))
	return htmlContent
}
