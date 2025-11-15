# scripts/smoke_test.ps1
$upload = "C:\Users\Akash\Downloads\HackOSpider - certificate.pdf"
$resp = curl.exe -s -X POST "http://localhost:8080/api/upload" -F "file=@$upload" -H "X-User-Id: dev-user-id"
Write-Host "Upload response: $resp"
# parse id manually or in PowerShell parse JSON
