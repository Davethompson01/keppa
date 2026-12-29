package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Davethompson01/keppa/config"
	"github.com/Davethompson01/keppa/internals/escrow"
	"github.com/Davethompson01/keppa/internals/middleware"
	"github.com/Davethompson01/keppa/internals/service"
)

type body struct {
	Reason     string `json:"reason"`
	Work       string `json:"work"`
	Resolution string `json:"resolution"`
	TxID       string `json:"txid"`
	PaymentID  string `json:"paymentId"`
}

func userID(r *http.Request) int64 {
	c, ok := r.Context().Value(middleware.ClaimsKey).(*service.Claims)
	if !ok {
		return 0
	}
	return int64(c.UserID)
}

func fail(w http.ResponseWriter, err error) {
	for target, status := range map[error]int{
		escrow.ErrNotFound: 404, escrow.ErrForbidden: 403, escrow.ErrConflict: 409, escrow.ErrInvalid: 400,
	} {
		if errors.Is(err, target) {
			respondJSON(w, status, false, target.Error(), nil)
			return
		}
	}
	log.Printf("escrow: %v", err)
	respondJSON(w, http.StatusInternalServerError, false, "Something went wrong", nil)
}

// action decodes the body, runs one escrow rule and reports the result.
func action(run func(r *http.Request, id int64, b body) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b body
		if r.ContentLength != 0 {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&b); err != nil {
				fail(w, escrow.ErrInvalid)
				return
			}
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err := run(r, id, b); err != nil {
			fail(w, err)
			return
		}
		respondJSON(w, http.StatusOK, true, "OK", nil)
	}
}

func GetEscrow(api config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		e, err := escrow.Get(r.Context(), api.DB, id, userID(r))
		if err != nil {
			fail(w, err)
			return
		}
		respondJSON(w, http.StatusOK, true, "OK", e)
	}
}

func SubmitWork(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, id int64, b body) error {
		return escrow.Submit(r.Context(), api.DB, id, userID(r), b.Work)
	})
}

func ApproveWork(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, id int64, _ body) error {
		return escrow.Approve(r.Context(), api.DB, id, userID(r))
	})
}

func CancelEscrow(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, id int64, _ body) error {
		return escrow.Cancel(r.Context(), api.DB, id, userID(r))
	})
}

func OpenDispute(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, id int64, b body) error {
		return escrow.Dispute(r.Context(), api.DB, id, userID(r), b.Reason)
	})
}

func ResolveDispute(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, id int64, b body) error {
		return escrow.Resolve(r.Context(), api.DB, id, userID(r), b.Resolution)
	})
}

func SettlePayout(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, id int64, b body) error {
		return escrow.Settle(r.Context(), api.DB, id, userID(r), b.TxID)
	})
}

func ApprovePayment(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, _ int64, b body) error {
		return escrow.ApprovePayment(r.Context(), api.DB, api.Pi, b.PaymentID, userID(r))
	})
}

func CompletePayment(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, _ int64, b body) error {
		return escrow.CompletePayment(r.Context(), api.DB, api.Pi, b.PaymentID, b.TxID, userID(r))
	})
}

// IncompletePayment finishes a payment the SDK reports as unfinished at login.
func IncompletePayment(api config.ApiConfig) http.HandlerFunc {
	return action(func(r *http.Request, _ int64, b body) error {
		p, err := api.Pi.GetPayment(r.Context(), b.PaymentID)
		if err != nil {
			return err
		}
		if p.Transaction == nil {
			return escrow.ApprovePayment(r.Context(), api.DB, api.Pi, b.PaymentID, userID(r))
		}
		return escrow.CompletePayment(r.Context(), api.DB, api.Pi, b.PaymentID, p.Transaction.TxID, userID(r))
	})
}
