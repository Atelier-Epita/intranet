package bank_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func TestQueries(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	paris := e.Connect(t, "paris")
	lyon := fakeConnection(t, e)
	day := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	e.Fake.Accs = []provider.Account{{Ref: "l1", Name: "Lyon", Currency: "EUR"}}
	e.Fake.Txs["l1"] = []provider.Transaction{
		{ID: "A", BookingDate: day, AmountCents: 500, Currency: "EUR"},
		{ID: "B", BookingDate: day, AmountCents: -200, Currency: "EUR"},
		{ID: "C", BookingDate: day.AddDate(0, 0, -1), AmountCents: 100, Currency: "EUR"},
	}
	for _, c := range []bank.Connection{paris, lyon} {
		if _, err := e.Bank.Sync(testenv.Service(), c); err != nil {
			t.Fatal(err)
		}
	}
	sites := authzclient.Scope{Sites: []string{"lyon"}}
	if cs, _ := e.Bank.Connections(ctx, bank.ConnectionFilter{Scope: sites}, "", 10); len(cs) != 1 || cs[0].ID != lyon.ID {
		t.Fatalf("connections %+v", cs)
	}
	if cs, _ := e.Bank.Connections(ctx, bank.ConnectionFilter{Scope: all, Status: bank.StatusActive, Site: "paris"}, "", 10); len(cs) != 1 {
		t.Fatal("connection filters")
	}
	if cs, _ := e.Bank.Connections(ctx, bank.ConnectionFilter{}, "", 10); len(cs) != 0 {
		t.Fatal("empty scope")
	}
	lyonAccs, _ := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: sites}, "", 10)
	if len(lyonAccs) != 1 {
		t.Fatalf("lyon accounts %+v", lyonAccs)
	}
	parisAccs, _ := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: all, Site: "paris", Status: bank.AccountActive}, "", 1)
	if len(parisAccs) != 1 {
		t.Fatal("limit")
	}
	byID := authzclient.Scope{IDs: []string{parisAccs[0].ID}}
	if as, _ := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: byID}, "", 10); len(as) != 1 || as[0].ID != parisAccs[0].ID {
		t.Fatal("account scope by id")
	}
	if a, err := e.Bank.Account(ctx, parisAccs[0].ID); err != nil || a.ARN().String() != "atl:finance:paris:account/"+a.ID {
		t.Fatalf("account %v", err)
	}
	txs, _ := e.Bank.Transactions(ctx, bank.TxFilter{Scope: sites}, nil, 2)
	if len(txs) != 2 || txs[0].BookingDate != "2026-10-01" || txs[0].ID < txs[1].ID {
		t.Fatalf("order %+v", txs)
	}
	next, _ := e.Bank.Transactions(ctx, bank.TxFilter{Scope: sites}, &pagination.Cursor{Key: txs[1].BookingDate, ID: txs[1].ID}, 2)
	if len(next) != 1 || next[0].ProviderID != "C" {
		t.Fatalf("next %+v", next)
	}
	if got, _ := e.Bank.Transactions(ctx, bank.TxFilter{Scope: all, Account: lyonAccs[0].ID, Direction: "debit"}, nil, 10); len(got) != 1 || got[0].ProviderID != "B" {
		t.Fatalf("debit %+v", got)
	}
	if got, _ := e.Bank.Transactions(ctx, bank.TxFilter{Scope: sites, Direction: "credit", From: "2026-10-01"}, nil, 10); len(got) != 1 {
		t.Fatalf("credit %+v", got)
	}
	if got, _ := e.Bank.Transactions(ctx, bank.TxFilter{Scope: authzclient.Scope{IDs: []string{lyonAccs[0].ID}}}, nil, 10); len(got) != 3 {
		t.Fatal("transaction scope by account")
	}
	for _, f := range []bank.TxFilter{{From: "x"}, {To: "2026-13-01"}, {Direction: "up"}} {
		if _, err := e.Bank.Transactions(ctx, f, nil, 10); status(err) != 422 {
			t.Fatalf("%+v: %v", f, err)
		}
	}
}
