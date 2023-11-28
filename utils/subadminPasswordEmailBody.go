package utils

import (
    "fmt"
    "os"

    "github.com/aws/aws-sdk-go-v2/aws"
)

func PasswordEmailBodyText(email string, otp string, websiteUrl string) *string {
    s := fmt.Sprintf(`## Subadmin Password for login

Please use this password for login.

Email: %v
Password: %v

Login URL: %v

If you didn’t request this, you can ignore this email.

Thanks,
***Recovery Homefinder***`, email, otp, websiteUrl)

    return aws.String(s)
}

func PasswordEmailBodyHtml(email string, otp string, websiteUrl string) *string {
    s := `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html xmlns="http://www.w3.org/1999/xhtml">
    <head>
        <meta http-equiv="Content-Type" content="text/html; charset=utf-8">
        <meta name="viewport" content="width=device-width, initial-scale=1.0">
        <title>Subadmin Password for login</title>
        <!--[if mso]><style type="text/css">body, table, td, a { font-family: Arial, Helvetica, sans-serif !important; }</style><![endif]-->
    </head>
    <body style="font-family: Helvetica, Arial, sans-serif; margin: 0px; padding: 0px; background-color: #ffffff;">
        <table role="presentation"
            style="width: 100%%; border-collapse: collapse; border: 0px; border-spacing: 0px; font-family: Arial, Helvetica, sans-serif; background-color: rgb(255, 255, 255);">
            <tbody>
                <tr>
                    <td align="center" style="padding: 1rem 2rem; vertical-align: top; width: 100%%;">
                        <table role="presentation" style="max-width: 600px; border-collapse: collapse; border: 0px; border-spacing: 0px; text-align: left;">
                            <tbody>
                                <tr>
                                    <td style="padding: 40px 0px 0px;">
                                        <div style="text-align: center;">
                                            <div style="padding-bottom: 20px;"><img src="%v/homeFinderLogo/recoveryHomefinderLogo.png" alt="recoveryHome" style="width: 100px;"></div>
                                        </div>
                                        <div style="padding: 20px; background-color: rgb(237, 237, 237);">
                                            <div style="color: rgb(19, 17, 18); text-align: center;">
                                                <h3>Password for login</h3>
                                                <p style="padding-bottom: 16px">Login Credentials</p>
                                                <p style="padding-bottom: 16px"><strong>Email:</strong> %v</p>
                                                <p style="padding-bottom: 16px"><strong>Password:</strong> %v</p>
                                                <p style="padding-bottom: 16px"><strong>Login URL:</strong> <a href="%v">%v</a></p>

                                                <p style="padding-bottom: 16px">If you didn’t request this, you can ignore this email.</p>

                                                <p style="padding-bottom: 16px">Thanks,<br><em><strong>Recovery Homefinder</strong></em></p>
                                            </div>
                                        </div>
                                        <div style="padding-top: 20px; color: rgb(254, 98, 98); text-align: center;">
                                            <p style="padding-bottom: 16px">Made with ♥ in UK</p>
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
</html>`
    res := fmt.Sprintf(s, os.Getenv("S3_BUCKET_URL"), email, otp, websiteUrl, websiteUrl)
    return aws.String(res)
}
