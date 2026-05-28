# Test poll-vote, ptv, buttons and list endpoints.
# Usage: .\scripts\test-interactive-send.ps1 -Phone 558591203123 -DeviceId berg

param(
    [string]$BaseUrl = "http://localhost:3000",
    [string]$ApiKey = "gowa_glb_local_dev_change_me_in_production",
    [string]$DeviceId = "berg",
    [string]$Phone = "558591203123"
)

$headers = @{
    "X-API-Key"    = $ApiKey
    "X-Device-Id"  = $DeviceId
    "Content-Type" = "application/json"
}

Write-Host "=== 1) Send poll ===" -ForegroundColor Cyan
$pollBody = @{
    phone    = $Phone
    question = "Teste API $(Get-Date -Format 'HH:mm:ss')"
    options  = @("Opcao A", "Opcao B")
    max_answer = 1
} | ConvertTo-Json
$pollResp = Invoke-RestMethod -Method Post -Uri "$BaseUrl/send/poll" -Headers $headers -Body $pollBody
$pollId = $pollResp.results.message_id
Write-Host "Poll ID: $pollId"

Start-Sleep -Seconds 2

Write-Host "`n=== 2) Vote in poll ===" -ForegroundColor Cyan
$voteBody = @{
    phone           = $Phone
    poll_message_id = $pollId
    options         = @("Opcao A")
    poll_from_me    = $true
} | ConvertTo-Json
$voteResp = Invoke-RestMethod -Method Post -Uri "$BaseUrl/send/poll-vote" -Headers $headers -Body $voteBody
Write-Host ($voteResp | ConvertTo-Json -Depth 5)

Write-Host "`n=== 3) Send buttons ===" -ForegroundColor Cyan
$buttonsBody = @{
    phone   = $Phone
    text    = "Escolha uma opcao"
    footer  = "Teste API"
    buttons = @(
        @{ id = "btn_yes"; text = "Sim" },
        @{ id = "btn_no"; text = "Nao" }
    )
} | ConvertTo-Json -Depth 5
$buttonsResp = Invoke-RestMethod -Method Post -Uri "$BaseUrl/send/buttons" -Headers $headers -Body $buttonsBody
Write-Host ($buttonsResp | ConvertTo-Json -Depth 5)

Write-Host "`n=== 4) Send list ===" -ForegroundColor Cyan
$listBody = @{
    phone       = $Phone
    title       = "Cardapio teste"
    description = "Selecione um item"
    button_text = "Ver opcoes"
    sections    = @(
        @{
            title = "Pratos"
            rows  = @(
                @{ id = "item_1"; title = "Pizza"; description = "Margherita" },
                @{ id = "item_2"; title = "Pasta"; description = "Bolonesa" }
            )
        }
    )
} | ConvertTo-Json -Depth 6
$listResp = Invoke-RestMethod -Method Post -Uri "$BaseUrl/send/list" -Headers $headers -Body $listBody
Write-Host ($listResp | ConvertTo-Json -Depth 5)

Write-Host "`n=== 5) Send PTV (optional - requires video file) ===" -ForegroundColor Cyan
Write-Host "Use: curl -X POST `"$BaseUrl/send/ptv`" -H `"X-API-Key: $ApiKey`" -H `"X-Device-Id: $DeviceId`" -F phone=$Phone -F video=@caminho/video.mp4"
