# Runs during installation (see "actions" in installer.yaml).
# Writes the settings the installer collected to a config file.
param(
    [string]$ServerUrl,
    [string]$EnrollKey
)
$ErrorActionPreference = 'Stop'

$dir = Join-Path $env:ProgramData 'Demo Co\Demo App'
New-Item -ItemType Directory -Force -Path $dir | Out-Null

$config = [ordered]@{
    serverUrl         = $ServerUrl
    enrollKeyProvided = [bool]$EnrollKey
    enrollKeyLength   = $EnrollKey.Length
    configuredAt      = (Get-Date).ToString('yyyy-MM-dd HH:mm:ss')
    configuredBy      = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
}
$config | ConvertTo-Json | Set-Content -Path (Join-Path $dir 'config.json') -Encoding UTF8

Write-Output "Wrote config.json for server $ServerUrl"
