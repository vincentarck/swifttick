$ErrorActionPreference = "Stop"

Write-Host "🚀 Starting Local Verification..." -ForegroundColor Green

# 1. Start App in Background
$env:DATABASE_URL = "postgres://swifttick:swifttick_secret@localhost:5432/swifttick?sslmode=disable"
$env:LOCKING_STRATEGY = "optimistic"
$appProcess = Start-Process -FilePath "go" -ArgumentList "run", "cmd/server/main.go" -PassThru -NoNewWindow

Write-Host "⏳ Waiting for server to start..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

try {
    # 2. Health Check
    $health = Invoke-RestMethod -Uri "http://localhost:8080/health"
    if ($health.status -eq "healthy") {
        Write-Host "✅ Server is Healthy!" -ForegroundColor Green
    } else {
        throw "Server unhealthy"
    }

    # 3. List Events
    Write-Host "`n🔍 Checking Events..."
    $events = Invoke-RestMethod -Uri "http://localhost:8080/events"
    if ($events.Count -gt 0) {
        Write-Host "✅ Found $($events.Count) events" -ForegroundColor Green
        $eventID = $events[0].id
        Write-Host "   Event ID: $eventID"
    } else {
        throw "No events found (Did migration run?)"
    }

    # 4. Check Tickets
    Write-Host "`n🎫 Checking Tickets..."
    $tickets = Invoke-RestMethod -Uri "http://localhost:8080/events/$eventID/tickets?available=true"
    if ($tickets.Count -gt 0) {
        Write-Host "✅ Found $($tickets.Count) available tickets" -ForegroundColor Green
        $ticketID = $tickets[0].id
        Write-Host "   Ticket ID: $ticketID"
    } else {
        throw "No tickets found"
    }

    # 5. Booking Test with Idempotency
    Write-Host "`n📝 Testing Booking with Idempotency..."
    $userID = "11111111-1111-1111-1111-111111111111"
    $idempotencyKey = "verify-loc-" + (Get-Random)
    
    $body = @{
        user_id = $userID
        ticket_id = $ticketID
    } | ConvertTo-Json

    # First Booking
    $response1 = Invoke-RestMethod -Uri "http://localhost:8080/bookings" `
        -Method Post `
        -Headers @{ "Idempotency-Key" = $idempotencyKey; "Content-Type" = "application/json" } `
        -Body $body
    
    Write-Host "✅ Booking 1 Success: $($response1.status)" -ForegroundColor Green

    # Duplicate Booking (Should be same response)
    $response2 = Invoke-RestMethod -Uri "http://localhost:8080/bookings" `
        -Method Post `
        -Headers @{ "Idempotency-Key" = $idempotencyKey; "Content-Type" = "application/json" } `
        -Body $body

    if ($response1.booking_id -eq $response2.booking_id) {
         Write-Host "✅ Idempotency Verified! (Booking IDs match)" -ForegroundColor Cyan
    } else {
        throw "Idempotency Failed: Booking IDs differ"
    }

} catch {
    Write-Host "❌ Error: $_" -ForegroundColor Red
} finally {
    # Cleanup
    Stop-Process -Id $appProcess.Id -Force
    Write-Host "`n🛑 Server Stopped" -ForegroundColor Yellow
}
