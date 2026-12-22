package settings_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestSettings(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	got, err := e.Settings.Get(ctx)
	if err != nil || got.VATNumber != "FR12123456789" || got.Accounts.Customers == "" || got.FiscalYearStartMonth != 1 {
		t.Fatalf("seeded %+v %v", got, err)
	}
	in := settings.Settings{VATNumber: "FR1", PaymentTermsDays: 45, FiscalYearStartMonth: 9,
		Accounts: settings.Accounts{Sales: "706100", Expenses: map[string]string{"meals": "625700"}}, Journals: settings.Journals{Sales: "VT"}}
	saved, err := e.Settings.Put(ctx, in)
	if err != nil || saved.Accounts.Sales != "706100" || saved.Accounts.Expenses["meals"] != "625700" || saved.Accounts.Bank == "" {
		t.Fatalf("put %+v %v", saved, err)
	}
	if got, _ := e.Settings.Get(ctx); got.FiscalYearStartMonth != 9 || got.PaymentTermsDays != 45 || got.Journals.Sales != "VT" {
		t.Fatalf("reload %+v", got)
	}
	if len(e.Audits(t, "finance.settings.update")) == 0 {
		t.Fatal("not audited")
	}
	bad := settings.Settings{PaymentTermsDays: 90, FiscalYearStartMonth: 13, IBAN: "FR76" + string(make([]byte, 40)),
		Accounts: settings.Accounts{Sales: "x"}, Journals: settings.Journals{Bank: "toolongjournal"}}
	f := problem.From(func() error { _, err := e.Settings.Put(ctx, bad); return err }()).Fields
	for _, k := range []string{"payment_terms_days", "fiscal_year_start_month", "iban", "accounts.sales", "journals"} {
		if f[k] == "" {
			t.Fatalf("%s not rejected: %v", k, f)
		}
	}
	empty := &settings.Service{Store: store.New(e.Store.Client, e.Store.Client.Database("finance_empty"), nil)}
	if d, err := empty.Get(ctx); err != nil || d.FiscalYearStartMonth != settings.Defaults().FiscalYearStartMonth {
		t.Fatalf("defaults %+v %v", d, err)
	}
}
