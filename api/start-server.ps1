cd "D:\JOHN\GO\orderflow\api"
go build -o .\tmp\main.exe .
Start-Process -FilePath ".\tmp\main.exe" -WorkingDirectory "D:\JOHN\GO\orderflow\api" -RedirectStandardOutput "tmp\server-8080.out.log" -RedirectStandardError "tmp\server-8080.err.log" -WindowStyle Hidden
Start-Sleep -Seconds 2
try {
    $r = Invoke-RestMethod -Uri "http://127.0.0.1:8080/api/v1/health" -Method Get -TimeoutSec 5
    $r | ConvertTo-Json -Compress
} catch {
    Write-Host "Server failed to start: $_"
}
