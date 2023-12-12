package utils

import (
	"fmt"
	"log"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var subject7 = "Subadmin Password"

func SendPasswordTransactionalEmail(to string, subadminName string, link string, websiteUrl string) error {
	from := mail.NewEmail("Recovery Homefinder", "mail@recoveryhomefinder.com ")
	subject := subject7
	toEmail := mail.NewEmail("Recipient", to)
	plainTextContent := fmt.Sprintf("Use this Password for Login: %s", link)
	htmlContent := GeneratePasswordSubadminBodyEmail(to, subadminName, link, websiteUrl)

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
func GeneratePasswordSubadminBodyEmail(email string, subadminName string, otp string, websiteUrl string) string {
	htmlContent := fmt.Sprintf(`
	<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html xmlns="http://www.w3.org/1999/xhtml">
    <head>
        <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Recovery Home Finder - Subadmin Welcome</title>
        <!--[if mso]><style type="text/css">body, table, td, a { font-family: Arial, Helvetica, sans-serif !important; }</style><![endif]-->
    </head>
    <body style="font-family: Helvetica, Arial, sans-serif; margin: 0px; padding: 0px; background-color: #ffffff;">
        <table role="presentation"
            style="width: 100%%; border-collapse: collapse; border: 0px; border-spacing: 0px; font-family: Arial, Helvetica, sans-serif; background-color: rgb(255, 255, 255);">
            <tbody>
                <tr>
                    <td align="left" style="padding: 1rem 2rem; vertical-align: top; width: 100%%;">
                        <table role="presentation" style="max-width: 600px; border-collapse: collapse; border: 0px; border-spacing: 0px; text-align: left; margin: 0 auto;">
                            <tbody>
                                <tr>
                                    <td style="padding: 40px 0px 0px;">
                                        <div style="padding-bottom: 20px;"><img src="%v/homeFinderLogo/recoveryHomefinderLogo.png" alt="recoveryHome" style="width: 100px;"><strong>Recovery Home Finder</strong></div>
                                        <div style="padding: 20px; background-color: rgb(237, 237, 237);">
                                            <div style="color: rgb(19, 17, 18);">
                                                <h3>Welcome as Sub-admin in Recovery Homefinder</h3>
                                                <p style="margin-bottom: 16px;">Dear %v,</p>
                                                <p style="margin-bottom: 16px;">I hope this email finds you well. We are delighted to inform you that you have been appointed as a Sub-Admin for Recovery Homefinder</p>
                                                <p style="margin-bottom: 16px;"><strong>Login Credentials:</strong></p>
                                                <ol style="padding-left: 20px;">
                                                    <li>Email: %v</li>
                                                    <li>Temporary Password: %v</li>
                                                </ol>
                                                <p style="margin-bottom: 16px;">URL: <a href="%v">%v</a></p>
                                                <p style="margin-bottom: 16px;"><strong>First Steps:</strong></p>
                                                <ol style="padding-left: 20px;">
                                                    <li>Login using the provided credentials.</li>
                                                    <li>Change your password to something secure immediately.</li>
                                                    <li>Familiarize yourself with your responsibilities and team members.</li>
                                                </ol>
                                                <p style="margin-bottom: 16px;">Best regards,</p>
                                                <p style="margin-bottom: 16px;">ADMIN</p>
                                            </div>
                                        </div>
                                        <div style="color: rgb(254, 98, 98); text-align: center;">
                                            <p style="margin-bottom: 16px;">Made with ♥ in UK</p>
                                        </div>
                                    </td>
                                </tr>
                            </tbody>
                        </table>
                    </td>
                </tr>
            </tbody>
        </table>
    </body>
</html>
	`, os.Getenv("S3_BUCKET_URL"), subadminName, email, otp, websiteUrl, websiteUrl)

	return htmlContent
}
