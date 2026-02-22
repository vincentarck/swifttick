import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate } from 'k6/metrics';

// Custom Metrics
const successfulBookings = new Counter('successful_bookings');
const failedBookings = new Counter('failed_bookings');
const lockConflicts = new Rate('lock_conflicts');

export const options = {
    scenarios: {
        // Phase 1: Browsing (Read Heavy)
        browsing: {
            executor: 'constant-vus',
            vus: 10,
            duration: '30s',
            exec: 'browseEvents',
        },
        // Phase 2: Ticket War (Write Heavy - High Contention)
        ticket_war: {
            executor: 'ramping-vus',
            startVUs: 0,
            stages: [
                { duration: '10s', target: 50 }, // Ramp up to 50 users quickly
                { duration: '20s', target: 50 }, // Stay at 50
                { duration: '10s', target: 0 },  // Ramp down
            ],
            gracefulStop: '5s',
            startTime: '30s', // Start after browsing
            exec: 'bookTicket',
        },
    },
    thresholds: {
        http_req_duration: ['p(95)<500'], // 95% of requests should be under 500ms
        lock_conflicts: ['rate<0.5'],     // Monitor conflict rate (expect high for optimistic)
    },
};

const BASE_URL = 'http://swifttick-app:8080'; // Use internal docker network

// 1. Browse Scenario
export function browseEvents() {
    const res = http.get(`${BASE_URL}/events`);
    check(res, { 'status is 200': (r) => r.status === 200 });
    sleep(1);
}

// 2. Booking Scenario
export function bookTicket() {
    // Step A: Pick a ticket (Naive approach: try a random seat in range)
    // In real world, we'd list availables first.
    // For this test, let's target the same event to cause contention.

    const headers = {
        'Content-Type': 'application/json',
        'Idempotency-Key': `k6-${Math.random()}-${new Date().getTime()}` // Unique per request
    };

    // Hardcoded known event/ticket for simplicity or setup data
    // Using the Seed Data ID
    const ticketID = '550e8400-e29b-41d4-a716-446655440001';
    // Ideally, we fetch tickets first.

    // Let's fetch available tickets first to make it realistic
    const listRes = http.get(`${BASE_URL}/events/550e8400-e29b-41d4-a716-446655440001/tickets?available=true`);

    // Check for array response
    let tickets = [];
    try {
        if (listRes.status === 200) {
            const body = listRes.json();
            if (Array.isArray(body) && body.length > 0) {
                tickets = body;
            } else {
                // Log weird response for debugging (rate limited to avoid spam)
                if (Math.random() < 0.01) {
                    console.log(`Unexpected body: ${listRes.body}`);
                }
            }
        }
    } catch (e) {
        // JSON parse error
    }

    if (tickets.length > 0) {
        const randomTicket = tickets[Math.floor(Math.random() * tickets.length)];

        const payload = JSON.stringify({
            user_id: '11111111-1111-1111-1111-111111111111',
            ticket_id: randomTicket.id,
        });

        const bookRes = http.post(`${BASE_URL}/bookings`, payload, { headers });

        if (bookRes.status === 201) {
            successfulBookings.add(1);
            lockConflicts.add(0);
        } else if (bookRes.status === 409) {
            // 409 Conflict logic (Optimistic Locking or Ticket Taken)
            failedBookings.add(1);
            lockConflicts.add(1);
        } else {
            failedBookings.add(1);
        }
    }

    sleep(0.5);
}
