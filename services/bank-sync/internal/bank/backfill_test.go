package bank_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func TestBackfill(t *testing.T) {
	e := testenv.New(t)
	c := fakeConnection(t, e)
	ctx := testenv.Service()
	jan := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	e.Fake.Accs = []provider.Account{{Ref: "a1", Name: "Courant", IBAN: "FR7630002005500000157845Z02", Currency: "EUR"}}
	e.Fake.Txs["a1"] = []provider.Transaction{
		{ID: "old1", BookingDate: jan, AmountCents: 100, Currency: "EUR"},
		{ID: "old2", BookingDate: jan.AddDate(0, 5, 0), AmountCents: 200, Currency: "EUR"},
	}
	for _, from := range []time.Time{e.Clock.Now().AddDate(0, 0, 2), e.Clock.Now().AddDate(-11, 0, 0)} {
		if _, err := e.Bank.Backfill(ctx, c, from); status(err) != 422 {
			t.Fatalf("backfill from %s: %v", from, err)
		}
	}
	if len(e.Fake.Windows) != 0 {
		t.Fatalf("provider called for an invalid range: %v", e.Fake.Windows)
	}
	res, err := e.Bank.Backfill(ctx, c, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || res.Imported != 2 || res.Accounts != 1 {
		t.Fatalf("backfill %+v %v", res, err)
	}
	ws := e.Fake.Windows
	if len(ws) < 2 || ws[0][0].Format(time.DateOnly) != "2026-01-01" || ws[len(ws)-1][1].Format(time.DateOnly) != "2026-10-07" {
		t.Fatalf("windows %v", ws)
	}
	for i, w := range ws {
		if days := w[1].Sub(w[0]).Hours()/24 + 1; days > 90 {
			t.Fatalf("window %d spans %.0f days", i, days)
		}
		if i > 0 && !w[0].Equal(ws[i-1][1].AddDate(0, 0, 1)) {
			t.Fatalf("window %d does not follow the previous one: %v", i, ws)
		}
	}
	again, err := e.Bank.Backfill(ctx, c, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || again.Imported != 0 {
		t.Fatalf("second backfill %+v %v", again, err)
	}
	if n := len(e.Published(t, bank.TransactionTopic, bank.EventTxImported)); n != 2 {
		t.Fatalf("%d events for 2 transactions", n)
	}
}
