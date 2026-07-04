<#
SMTP test script for Outlook (STARTTLS on port 587)
Reads credentials from inline variables (DO NOT COMMIT REAL PASSWORD TO VCS in production).
Usage (PowerShell 5/7):
  pwsh -File .\scripts\test-smtp.ps1 -To you@example.com -Subject "Test" -Body "Hello" [-Verbose]
#>
[CmdletBinding()]
param(
  [Parameter(Mandatory=$true)][string]$To,
  [string]$Subject = "OneAuth SMTP Test",
  [string]$Body = "Test email from OneAuth SMTP script",
  [string]$From = "h2oslabs@outlook.com"
)

# Outlook SMTP settings from kratos.local.yml
$SmtpHost = "smtp-mail.outlook.com"
$SmtpPort = 587  # STARTTLS
$Username  = "h2oslabs@outlook.com"
# Password in config had '@' encoded as %40. Decode if you copy from connection_uri.
$PasswordEncoded = "bA7M3kk%40aV.zPRC"
$Password = [System.Web.HttpUtility]::UrlDecode($PasswordEncoded)

Write-Verbose "Decoded password: $Password"

# Force TLS 1.2 for STARTTLS on older .NET/OS defaults
try {
  [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
} catch { }

# Create credential object
$securePwd = ConvertTo-SecureString -String $Password -AsPlainText -Force
$cred = New-Object System.Management.Automation.PSCredential($Username, $securePwd)

# .NET SmtpClient is deprecated; acceptable for a simple test. For production prefer MailKit.
try {
  $client = New-Object System.Net.Mail.SmtpClient($SmtpHost, $SmtpPort)
  $client.EnableSsl = $true            # Triggers STARTTLS negotiation on port 587
  $client.UseDefaultCredentials = $false
  $client.DeliveryMethod = [System.Net.Mail.SmtpDeliveryMethod]::Network
  $client.Credentials = $cred

  # Optional: Timeout
  $client.Timeout = 15000

  $mail = New-Object System.Net.Mail.MailMessage
  $mail.From = $From
  $mail.To.Add($To)
  $mail.Subject = $Subject
  $mail.Body = $Body

  Write-Host "Sending test email to $To via $SmtpHost:$SmtpPort (STARTTLS)..."
  $client.Send($mail)
  Write-Host "Email sent successfully." -ForegroundColor Green
}
catch {
  Write-Error "Failed to send email: $($_.Exception.Message)"
  if ($_.Exception.InnerException) { Write-Error ("Inner: " + $_.Exception.InnerException.Message) }
  # Common hint for Microsoft: SMTP AUTH may be disabled or MFA requires app password
  Write-Warning "If this is a Microsoft/Outlook account, ensure SMTP AUTH is enabled or use an app password if MFA is on."
}
finally {
  if ($mail) { $mail.Dispose() }
  if ($client) { $client.Dispose() }
}

<#
Verification tips:
1. To confirm STARTTLS: Run with -Verbose then capture network packets (e.g., Wireshark) and look for STARTTLS command.
2. For a pure handshake test (no auth) you can use openssl from Git Bash:
   openssl s_client -starttls smtp -connect smtp-mail.outlook.com:587 -crlf -quiet
3. Disable STARTTLS in Kratos by appending ?disable_starttls=true to connection_uri (NOT recommended).
#>
