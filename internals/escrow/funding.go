package escrow

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Davethompson01/keppa/internals/pi"
)

// Gateway is the part of the Pi API that funding needs.
type Gateway interface {
	GetPayment(ctx context.Context, id string) (pi.Payment, error)
	ApprovePayment(ctx context.Context, id string) (pi.Payment, error)
	CompletePayment(ctx context.Context, id, txid string) (pi.Payment, error)
}

// owned fetches the payment from Pi (never trusting the browser) and checks it is the caller's.
func owned(ctx context.Context, db *sql.DB, gw Gateway, paymentID string, userID int64) (pi.Payment, error) {
	p, err := gw.GetPayment(ctx, paymentID)
	if err != nil {
		return p, err
	}
	var uid string
	if err := db.QueryRowContext(ctx, `SELECT pi_uid FROM users WHERE id=$1`, userID).Scan(&uid); err != nil {
		return p, err
	}
	if p.UserUID != uid || p.Direction != "user_to_app" || p.Identifier != paymentID {
		return p, ErrForbidden
	}
	return p, nil
}

// ApprovePayment checks the payment against the escrow BEFORE the user can send money.
func ApprovePayment(ctx context.Context, db *sql.DB, gw Gateway, paymentID string, userID int64) error {
	p, err := owned(ctx, db, gw, paymentID, userID)
	if err != nil {
		return err
	}
	if p.Cancelled() {
		return ErrConflict
	}

	// Release an earlier attempt that Pi says was abandoned.
	var old string
	err = db.QueryRowContext(ctx, `SELECT pi_payment_id FROM payments
		WHERE escrow_id=$1 AND status='APPROVED'`, p.Metadata.EscrowID).Scan(&old)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if old != "" && old != paymentID {
		prev, err := gw.GetPayment(ctx, old)
		if err != nil {
			return err
		}
		if !prev.Cancelled() {
			return ErrConflict
		}
		if _, err := db.ExecContext(ctx, `UPDATE payments SET status='CANCELLED'
			WHERE pi_payment_id=$1 AND status='APPROVED'`, old); err != nil {
			return err
		}
	}

	err = withLock(ctx, db, p.Metadata.EscrowID, func(tx *sql.Tx, e Escrow) error {
		if e.ClientID != userID {
			return ErrForbidden
		}
		if e.Status != AwaitingFunding {
			return ErrConflict
		}
		if !p.Amount.Equal(e.Amount) {
			return ErrConflict
		}
		var other bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM payments
			WHERE escrow_id=$1 AND status<>'CANCELLED' AND pi_payment_id<>$2)`, e.ID, paymentID).Scan(&other); err != nil {
			return err
		}
		if other {
			return ErrConflict
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO payments (escrow_id,payer_id,pi_payment_id,amount,status)
			VALUES ($1,$2,$3,$4,'APPROVED') ON CONFLICT (pi_payment_id) DO NOTHING`,
			e.ID, userID, paymentID, p.Amount)
		return err
	})
	if err != nil || p.Status.DeveloperApproved {
		return err
	}
	_, err = gw.ApprovePayment(ctx, paymentID)
	return err
}

// CompletePayment verifies the blockchain transaction, then marks the escrow funded.
// Safe to call again after a crash or timeout.
func CompletePayment(ctx context.Context, db *sql.DB, gw Gateway, paymentID, txid string, userID int64) error {
	p, err := owned(ctx, db, gw, paymentID, userID)
	if err != nil {
		return err
	}
	if txid == "" || p.Transaction == nil || p.Transaction.TxID != txid || !p.Transaction.Verified {
		return ErrConflict
	}

	var escrowID int64
	err = db.QueryRowContext(ctx, `SELECT escrow_id FROM payments WHERE pi_payment_id=$1`, paymentID).Scan(&escrowID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	if !p.Status.DeveloperCompleted {
		if _, err := gw.CompletePayment(ctx, paymentID, txid); err != nil {
			return err
		}
	}

	return withLock(ctx, db, escrowID, func(tx *sql.Tx, e Escrow) error {
		res, err := tx.ExecContext(ctx, `UPDATE payments SET status='COMPLETED', txid=$1
			WHERE pi_payment_id=$2 AND status='APPROVED'`, txid, paymentID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil // already recorded
		}
		if err := post(ctx, tx, e.ID, Funded, "PI_ASSET", "ESCROW_LIABILITY", p.Amount); err != nil {
			return err
		}
		switch e.Status {
		case AwaitingFunding:
			if err := setJobStatus(ctx, tx, e.JobID, "open"); err != nil {
				return err
			}
			return setStatus(ctx, tx, e.ID, Funded)
		case Cancelled: // cancelled while the money was in flight: give it back
			return queuePayout(ctx, tx, e, "REFUND")
		}
		return ErrConflict
	})
}
