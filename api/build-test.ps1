cd "D:\JOHN\GO\orderflow\api"
$result1 = go build ./...
Write-Host "build: $$result1"
$result2 = go vet ./...
Write-Host "vet: $result2"
$result3 = go test ./...
Write-Host "test: $result3"
if ($result1 -ne 0 -or $result2 -ne 0 -or $result3 -ne 0) {
    exit 1
}
