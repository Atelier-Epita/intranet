package enablebanking

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

type party struct {
	Name string `json:"name"`
}

type transaction struct {
	EntryReference  string   `json:"entry_reference"`
	TransactionID   string   `json:"transaction_id"`
	Amount          amount   `json:"transaction_amount"`
	Indicator       string   `json:"credit_debit_indicator"`
	Status          string   `json:"status"`
	BookingDate     string   `json:"booking_date"`
	ValueDate       string   `json:"value_date"`
	TransactionDate string   `json:"transaction_date"`
	Creditor        *party   `json:"creditor"`
	Debtor          *party   `json:"debtor"`
	Remittance      []string `json:"remittance_information"`
	Code            *struct {
		Description string `json:"description"`
		Code        string `json:"code"`
	} `json:"bank_transaction_code"`
}

// Transactions reads the booked transactions of an account, following continuation keys.
func (e *EnableBanking) Transactions(ctx context.Context, _ provider.Session, ref string, from, to time.Time) ([]provider.Transaction, error) {
	var out []provider.Transaction
	key := ""
	for range maxPages {
		q := url.Values{"date_from": {from.Format(time.DateOnly)}, "date_to": {to.Format(time.DateOnly)}}
		if key != "" {
			q.Set("continuation_key", key)
		}
		var page struct {
			Transactions    []transaction `json:"transactions"`
			ContinuationKey string        `json:"continuation_key"`
		}
		path := "/accounts/" + url.PathEscape(ref) + "/transactions?" + q.Encode()
		if err := e.call(ctx, http.MethodGet, path, nil, &page); err != nil {
			return nil, err
		}
		for _, t := range page.Transactions {
			if t.Status != "" && t.Status != "BOOK" {
				continue
			}
			tx, err := t.convert()
			if err != nil {
				return nil, err
			}
			out = append(out, tx)
		}
		if page.ContinuationKey == "" || page.ContinuationKey == key {
			return out, nil
		}
		key = page.ContinuationKey
	}
	return nil, fmt.Errorf("enablebanking: more than %d transaction pages", maxPages)
}

func (t transaction) convert() (provider.Transaction, error) {
	cents, err := provider.ParseCents(t.Amount.Amount)
	if err != nil {
		return provider.Transaction{}, err
	}
	if cents < 0 {
		cents = -cents
	}
	var other *party
	if t.Indicator == "DBIT" {
		cents, other = -cents, t.Creditor
	} else {
		other = t.Debtor
	}
	booking, err := date(t.BookingDate, t.TransactionDate, t.ValueDate)
	if err != nil {
		return provider.Transaction{}, err
	}
	tx := provider.Transaction{
		ID: t.id(), BookingDate: booking, AmountCents: cents, Currency: t.Amount.Currency,
		Remittance: strings.TrimSpace(strings.Join(t.Remittance, " ")),
	}
	if other != nil {
		tx.Counterparty = strings.TrimSpace(other.Name)
	}
	if v, err := time.Parse(time.DateOnly, t.ValueDate); err == nil {
		tx.ValueDate = &v
	}
	if t.Code != nil {
		tx.Category = strings.TrimSpace(t.Code.Description + " " + t.Code.Code)
	}
	return tx, nil
}

// id returns the provider identifier, or a content hash when the bank gives none.
func (t transaction) id() string {
	if t.EntryReference != "" {
		return t.EntryReference
	}
	if t.TransactionID != "" {
		return t.TransactionID
	}
	h := sha256.Sum256([]byte(strings.Join([]string{t.BookingDate, t.ValueDate, t.Amount.Amount, t.Amount.Currency,
		t.Indicator, strings.Join(t.Remittance, "|")}, "\x1f")))
	return "h:" + hex.EncodeToString(h[:16])
}

func date(vs ...string) (time.Time, error) {
	for _, v := range vs {
		if v == "" {
			continue
		}
		return time.Parse(time.DateOnly, v)
	}
	return time.Time{}, fmt.Errorf("enablebanking: transaction without date")
}
