package api

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func TestSortedTransactions(t *testing.T) {
	x := newHarness(t)
	if _, err := x.env.Bank.Sync(testenv.Service(), x.env.Connect(t, "paris")); err != nil {
		t.Fatal(err)
	}
	x.authz.Grant(reader, PermRead, paris)
	testkit.CheckSorts(t, x.API, reader, "/v1/bank/transactions?site=paris", bank.TxSorts)
}
