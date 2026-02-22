$ErrorActionPreference = "Continue"
Write-Output "🚀 STARTING FINAL VERIFICATION"

# 1. Start App
$env:DATABASE_URL = "postgres://swifttick:swifttick_secret@localhost:5432/swifttick?sslmode=disable"
$env:LOCKING_STRATEGY = "optimistic"
$app = Start-Process -FilePath "./bin/swifttick.exe" -PassThru -NoNewWindow
Start-Sleep -Seconds 5

try {
    # 2. Get Data
    $e = Invoke-RestMethod "http://127.0.0.1:8080/events"
    $eid = $e[0].id
    Write-Output "✅ Event Found: $($e[0].name)"

    $t = Invoke-RestMethod "http://127.0.0.1:8080/events/$eid/tickets?available=true"
    $tid = $t[0].id
    Write-Output "✅ Ticket Found: $($t[0].seat_number)"

    # 3. Booking & Idempotency
    $key = "final-test-" + (Get-Random)
    $body = @{ user_id="11111111-1111-1111-1111-111111111111"; ticket_id=$tid } | ConvertTo-Json
    
    $r1 = Invoke-RestMethod -Uri "http://127.0.0.1:8080/bookings" -Method Post -Headers @{"Idempotency-Key"=$key} -Body $body -ContentType "application/json"
    Write-Output "✅ Booking 1: $($r1.status)"

    $r2 = Invoke-RestMethod -Uri "http://127.0.0.1:8080/bookings" -Method Post -Headers @{"Idempotency-Key"=$key} -Body $body -ContentType "application/json"
    Write-Output "✅ Booking 2 (Replay): $($r2.status)"

    if ($r1.booking_id -eq $r2.booking_id) {
        Write-Output "🎉 IDEMPOTENCY VERIFIED: MATCHING IDs"
    } else {
        Write-Output "❌ IDEMPOTENCY FAILED"
    }
} catch {
    Write-Output "❌ ERROR: $_"
} finally {
    Stop-Process -Id $app.Id -Force
}
