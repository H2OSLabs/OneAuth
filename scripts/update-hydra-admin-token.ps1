Param(
    [string]$HydraPublicUrl = $Env:HYDRA_PUBLIC_URL,
    [string]$ClientId = $Env:HYDRA_ADMIN_CLIENT_ID,
    [string]$ClientSecret = $Env:HYDRA_ADMIN_CLIENT_SECRET,
    [string]$Scope = "hydra.admin",
    [string]$EnvFile = ".env.local",
    [switch]$VerboseOutput
)

function Write-Info($msg) {
    if ($VerboseOutput) {
        Write-Host $msg -ForegroundColor Cyan
    } else {
        Write-Host $msg
    }
}

if (-not $HydraPublicUrl) {
    throw "Hydra public URL is required. Set HYDRA_PUBLIC_URL or pass -HydraPublicUrl."
}
if (-not $ClientId) {
    throw "Hydra admin client id is required. Set HYDRA_ADMIN_CLIENT_ID or pass -ClientId."
}
if (-not $ClientSecret) {
    throw "Hydra admin client secret is required. Set HYDRA_ADMIN_CLIENT_SECRET or pass -ClientSecret."
}
if (-not (Test-Path $EnvFile)) {
    throw "Env file '$EnvFile' does not exist."
}

$tokenEndpoint = "$($HydraPublicUrl.TrimEnd('/'))/oauth2/token"
$body = "grant_type=client_credentials&client_id=$([uri]::EscapeDataString($ClientId))&client_secret=$([uri]::EscapeDataString($ClientSecret))&scope=$([uri]::EscapeDataString($Scope))"

Write-Info "Requesting Hydra admin token from $tokenEndpoint ..."
$response = Invoke-RestMethod -Method Post -Uri $tokenEndpoint -Body $body -ContentType "application/x-www-form-urlencoded"

if (-not $response.access_token) {
    throw "Hydra token response does not contain access_token. Raw response: $($response | ConvertTo-Json -Depth 5)"
}

$token = $response.access_token
Write-Info "Token acquired (expires in $($response.expires_in)s). Updating $EnvFile ..."

$envContent = Get-Content $EnvFile

$tokenLine = "HYDRA_ADMIN_TOKEN=$token"
if ($envContent -match '^HYDRA_ADMIN_TOKEN=') {
    $envContent = $envContent -replace '^HYDRA_ADMIN_TOKEN=.*', $tokenLine
} else {
    $envContent += ""
    $envContent += "# Updated on $(Get-Date -Format "yyyy-MM-dd HH:mm:ss")"
    $envContent += $tokenLine
}

Set-Content -Path $EnvFile -Value $envContent -Encoding UTF8

Write-Info "HYDRA_ADMIN_TOKEN updated. Restart OneAuth to pick up the new token."
