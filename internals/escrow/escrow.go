// Package escrow holds every rule about when money may move.
//
//	AWAITING_FUNDING -> FUNDED -> IN_PROGRESS -> SUBMITTED -> RELEASING -> RELEASED
//	IN_PROGRESS/SUBMITTED -> DISPUTED -> RELEASING or REFUNDING
//	FUNDED -> REFUNDING -> REFUNDED;  AWAITING_FUNDING -> CANCELLED
//
// Every change locks the escrow row first, so two requests cannot both act on it.
package escrow

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	AwaitingFunding = "AWAITING_FUNDING"
	Funded          = "FUNDED"
	InProgress      = "IN_PROGRESS"
	Submitted       = "SUBMITTED"
	Disputed        = "DISPUTED"
	Releasing       = "RELEASING"
	Released        = "RELEASED"
	Refunding       = "REFUNDING"
	Refunded        = "REFUNDED"
	Cancelled       = "CANCELLED"
)

// FeeRate is the platform's cut, taken from the freelancer's payout only.
var FeeRate = decimal.RequireFromString("0.05")

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("you are not allowed to do this")
	ErrConflict  = errors.New("not allowed in the current state")
	ErrInvalid   = errors.New("invalid input")
)

type Escrow struct {
	ID         int64           `json:"id"`
	JobID      int64           `json:"job_id"`
	ClientID   int64           `json:"client_id"`
	ProviderID *int64          `json:"provider_id"`
	Amount     decimal.Decimal `json:"amount"`
	Status     string          `json:"status"`
	Submission string          `json:"submission,omitempty"`
}

const columns = `id, job_id, client_id, provider_id, amount, status, COALESCE(submission,'')`

type row interface{ Scan(...any) error }

func scan(r row) (e Escrow, err error) {
	err = r.Scan(&e.ID, &e.JobID, &e.ClientID, &e.ProviderID, &e.Amount, &e.Status, &e.Submission)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

func (e Escrow) isProvider(userID int64) bool { return e.ProviderID != nil && *e.ProviderID == userID }

// Get returns an escrow only to its two parties.
func Get(ctx context.Context, db *sql.DB, id, userID int64) (Escrow, error) {
	e, err := scan(db.QueryRowContext(ctx, `SELECT `+columns+` FROM escrows WHERE id=$1`, id))
	if err == nil && e.ClientID != userID && !e.isProvider(userID) {
		return Escrow{}, ErrNotFound
	}
	return e, err
}

func inTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// withLock runs fn while holding the escrow's row lock.
func withLock(ctx context.Context, db *sql.DB, id int64, fn func(*sql.Tx, Escrow) error) error {
	return inTx(ctx, db, func(tx *sql.Tx) error {
		e, err := scan(tx.QueryRowContext(ctx, `SELECT `+columns+` FROM escrows WHERE id=$1 FOR UPDATE`, id))
		if err != nil {
			return err
		}
		return fn(tx, e)
	})
}

func setStatus(ctx context.Context, tx *sql.Tx, id int64, status string) error {
	_, err := tx.ExecContext(ctx, `UPDATE escrows SET status=$1, updated_at=NOW() WHERE id=$2`, status, id)
	return err
}

func setJobStatus(ctx context.Context, tx *sql.Tx, jobID int64, status string) error {
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET status=$1 WHERE job_id=$2`, status, jobID)
	return err
}

func post(ctx context.Context, tx *sql.Tx, id int64, event, debit, credit string, amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO ledger_entries (escrow_id,event,debit,credit,amount)
		VALUES ($1,$2,$3,$4,$5)`, id, event, debit, credit, amount)
	return err
}

// queuePayout records money owed. Nothing is "paid" until Settle confirms it.
func queuePayout(ctx context.Context, tx *sql.Tx, e Escrow, kind string) error {
	recipient, fee, status := e.ClientID, decimal.Zero, Refunding
	if kind == "RELEASE" {
		if e.ProviderID == nil {
			return ErrConflict
		}
		recipient, status = *e.ProviderID, Releasing
		fee = e.Amount.Mul(FeeRate).RoundDown(7)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO payouts (escrow_id,recipient_id,kind,amount,fee)
		VALUES ($1,$2,$3,$4,$5)`, e.ID, recipient, kind, e.Amount.Sub(fee), fee); err != nil {
		return err
	}
	return setStatus(ctx, tx, e.ID, status)
}

// Submit: only the assigned freelancer, only while work is in progress.
func Submit(ctx context.Context, db *sql.DB, id, userID int64, work string) error {
	if strings.TrimSpace(work) == "" {
		return ErrInvalid
	}
	return withLock(ctx, db, id, func(tx *sql.Tx, e Escrow) error {
		if !e.isProvider(userID) {
			return ErrForbidden
		}
		if e.Status != InProgress {
			return ErrConflict
		}
		if _, err := tx.ExecContext(ctx, `UPDATE escrows SET submission=$1 WHERE id=$2`, work, id); err != nil {
			return err
		}
		return setStatus(ctx, tx, id, Submitted)
	})
}

// Approve: only the client, only after work was submitted.
func Approve(ctx context.Context, db *sql.DB, id, userID int64) error {
	return withLock(ctx, db, id, func(tx *sql.Tx, e Escrow) error {
		if e.ClientID != userID {
			return ErrForbidden
		}
		if e.Status != Submitted {
			return ErrConflict
		}
		if err := setJobStatus(ctx, tx, e.JobID, "completed"); err != nil {
			return err
		}
		return queuePayout(ctx, tx, e, "RELEASE")
	})
}

// Cancel: only the client, and never once a freelancer is assigned.
func Cancel(ctx context.Context, db *sql.DB, id, userID int64) error {
	return withLock(ctx, db, id, func(tx *sql.Tx, e Escrow) error {
		if e.ClientID != userID {
			return ErrForbidden
		}
		if e.Status != AwaitingFunding && e.Status != Funded {
			return ErrConflict
		}
		if err := setJobStatus(ctx, tx, e.JobID, "cancelled"); err != nil {
			return err
		}
		if e.Status == Funded {
			return queuePayout(ctx, tx, e, "REFUND")
		}
		return setStatus(ctx, tx, id, Cancelled)
	})
}

// Dispute freezes the funds. Either party may open one.
func Dispute(ctx context.Context, db *sql.DB, id, userID int64, reason string) error {
	if strings.TrimSpace(reason) == "" {
		return ErrInvalid
	}
	return withLock(ctx, db, id, func(tx *sql.Tx, e Escrow) error {
		if e.ClientID != userID && !e.isProvider(userID) {
			return ErrForbidden
		}
		if e.Status != InProgress && e.Status != Submitted {
			return ErrConflict
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO disputes (escrow_id,opened_by,reason)
			VALUES ($1,$2,$3)`, id, userID, reason); err != nil {
			return err
		}
		return setStatus(ctx, tx, id, Disputed)
	})
}

// Resolve: admin only (checked by middleware). kind is RELEASE or REFUND.
func Resolve(ctx context.Context, db *sql.DB, id, adminID int64, kind string) error {
	if kind != "RELEASE" && kind != "REFUND" {
		return ErrInvalid
	}
	return withLock(ctx, db, id, func(tx *sql.Tx, e Escrow) error {
		if e.ClientID == adminID || e.isProvider(adminID) {
			return ErrForbidden // no judging your own dispute
		}
		if e.Status != Disputed {
			return ErrConflict
		}
		if _, err := tx.ExecContext(ctx, `UPDATE disputes SET resolution=$1, resolved_by=$2, resolved_at=NOW()
			WHERE escrow_id=$3 AND resolution IS NULL`, kind, adminID, id); err != nil {
			return err
		}
		jobStatus := "completed"
		if kind == "REFUND" {
			jobStatus = "cancelled"
		}
		if err := setJobStatus(ctx, tx, e.JobID, jobStatus); err != nil {
			return err
		}
		return queuePayout(ctx, tx, e, kind)
	})
}

// Settle: admin records the blockchain txid after sending the Pi.
func Settle(ctx context.Context, db *sql.DB, id, adminID int64, txid string) error {
	if strings.TrimSpace(txid) == "" {
		return ErrInvalid
	}
	return withLock(ctx, db, id, func(tx *sql.Tx, e Escrow) error {
		final := Released
		switch e.Status {
		case Releasing:
		case Refunding:
			final = Refunded
		default:
			return ErrConflict
		}
		var amount, fee decimal.Decimal
		if err := tx.QueryRowContext(ctx, `UPDATE payouts SET status='COMPLETED', txid=$1,
			settled_by=$2, settled_at=NOW() WHERE escrow_id=$3 AND status='PENDING'
			RETURNING amount, fee`, txid, adminID, id).Scan(&amount, &fee); err != nil {
			return err
		}
		if err := post(ctx, tx, id, final, "ESCROW_LIABILITY", "PI_ASSET", amount); err != nil {
			return err
		}
		if err := post(ctx, tx, id, final, "ESCROW_LIABILITY", "FEE_REVENUE", fee); err != nil {
			return err
		}
		return setStatus(ctx, tx, id, final)
	})
}
