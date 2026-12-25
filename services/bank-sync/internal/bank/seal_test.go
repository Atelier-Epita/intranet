package bank_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func TestTextsSealed(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	e.Fake.Accs = []provider.Account{{Ref: "a", Name: "Compte", Currency: "EUR"}}
	e.Fake.Txs["a"] = []provider.Transaction{{ID: "p1", BookingDate: e.Clock.Now(), AmountCents: 100, Currency: "EUR",
		Counterparty: "Jean Dupont", Remittance: "Don Dupont"}}
	if _, err := e.Bank.Sync(ctx, fakeConnection(t, e)); err != nil {
		t.Fatal(err)
	}
	inClear := func(b []byte) bool { return bytes.Contains(b, []byte("Dupont")) }
	stored, err := e.Store.Transactions.FindOne(ctx, bson.D{}).Raw()
	if err != nil || inClear(stored) {
		t.Fatalf("stored in clear: %v %s", err, stored)
	}
	evs := e.Published(t, bank.TransactionTopic, bank.EventTxImported)
	var data bank.ImportedData
	if len(evs) != 1 || inClear(evs[0].Data) || json.Unmarshal(evs[0].Data, &data) != nil {
		t.Fatalf("published %v", evs)
	}
	id, b64, _ := strings.Cut(data.Texts, ":")
	sealed, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatal(err)
	}
	if raw, err := e.KEK.Unwrap(sealed); err != nil || id != e.KEK.ID() || string(raw) != `{"counterparty":"Jean Dupont","remittance":"Don Dupont"}` {
		t.Fatalf("event texts %s %v", raw, err)
	}
	expectTexts(t, e, 1)
}

// expectTexts checks that n transactions are read with their texts in clear.
func expectTexts(t *testing.T, e *testenv.Env, n int) {
	t.Helper()
	txs, err := e.Bank.Transactions(testenv.Service(), bank.TxFilter{Scope: all}, nil, 10)
	if err != nil || len(txs) != n {
		t.Fatalf("list %+v %v", txs, err)
	}
	for _, tx := range txs {
		if tx.Counterparty != "Jean Dupont" || tx.Remittance != "Don Dupont" {
			t.Fatalf("texts %+v", tx)
		}
	}
}

func TestSealStored(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	for _, id := range []string{"t1", "t2"} {
		if _, err := e.Store.Transactions.InsertOne(ctx, bank.Transaction{ID: id, AccountID: "a", ProviderID: id,
			BookingDate: e.Clock.Now().Format(time.DateOnly), Counterparty: "Jean Dupont", Remittance: "Don Dupont"}); err != nil {
			t.Fatal(err)
		}
	}
	expectTexts(t, e, 2)
	if n, err := e.Bank.SealStored(ctx); err != nil || n != 2 {
		t.Fatalf("sealed %d %v", n, err)
	}
	old, _, err := mongox.Get[bank.Transaction](ctx, e.Store.Transactions, mongox.ByID("t1"))
	if err != nil || old.Counterparty == "Jean Dupont" || old.Remittance == "Don Dupont" {
		t.Fatalf("still in clear %+v %v", old, err)
	}
	expectTexts(t, e, 2)
	if n, err := e.Bank.SealStored(ctx); err != nil || n != 0 {
		t.Fatalf("sealed again %d %v", n, err)
	}
}
