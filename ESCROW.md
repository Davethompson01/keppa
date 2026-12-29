# Pi login and escrow

## Setup
1. Apply `migration/001_schema.sql` to an empty Postgres database.
2. `.env`: DB_URL, PORT, PI_API_KEY, JWT_SECRET_KEY (long random string, new).
   Optional PI_API_URL (default https://api.minepi.com/v2). If BASE_URL or API_KEY were meant for this, they are unused.
3. Make an admin: `UPDATE users SET is_admin = TRUE WHERE pi_username = '...';`
4. Frontend: use `frontend-pi/pi.ts`.

## States
AWAITING_FUNDING -> FUNDED -> IN_PROGRESS -> SUBMITTED -> RELEASING -> RELEASED

| Action | Who | Allowed when | Result |
|---|---|---|---|
| Fund (POST /job, then Pi payment) | client | AWAITING_FUNDING, exact amount | FUNDED, job opens |
| Accept applicant | client | FUNDED | IN_PROGRESS |
| Submit | freelancer | IN_PROGRESS | SUBMITTED |
| Approve | client | SUBMITTED | RELEASING (95% to freelancer, 5% fee) |
| Cancel | client | AWAITING_FUNDING | CANCELLED |
| Cancel | client | FUNDED | REFUNDING (full refund) |
| Dispute | either party | IN_PROGRESS, SUBMITTED | DISPUTED (frozen) |
| Resolve RELEASE/REFUND | admin, not a party | DISPUTED | RELEASING / REFUNDING |
| Settle with txid | admin | RELEASING, REFUNDING | RELEASED / REFUNDED |

## Payouts are manual
Send the amount in the `payouts` row from the app wallet, then POST /v1/admin/escrows/{id}/settle {"txid":"..."}.
The txid is recorded as given; it is not yet checked against the blockchain.

## Not done
- Deadlines and auto-release when a client goes silent (freelancer can dispute for now).
- Partial splits, dispute emails.
- Endpoints to list escrows, payouts and jobs.
- GET /application/{id} lets any logged-in user read any application.
- The dashboard and offer queries don't match the schema and have no routes.
