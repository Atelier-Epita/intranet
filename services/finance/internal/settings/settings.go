// Package settings holds the finance settings (seller tax details, invoicing defaults and the
// accounting mapping) and the seller identity read from the authz organisation settings.
package settings

import (
	"cmp"
	"context"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// defaultLatePenalty is the legal minimum late payment penalty mention.
const defaultLatePenalty = "Taux d'intérêt appliqué par la BCE à son opération de refinancement la plus récente, majoré de 10 points"

// Accounts maps business flows to accounts of the (simplified) French associative chart.
type Accounts struct {
	Customers     string `bson:"customers" json:"customers"`
	Suppliers     string `bson:"suppliers" json:"suppliers"`
	Members       string `bson:"members" json:"members"`
	Bank          string `bson:"bank" json:"bank"`
	Sales         string `bson:"sales" json:"sales"`
	Purchases     string `bson:"purchases" json:"purchases"`
	BankFees      string `bson:"bank_fees" json:"bank_fees"`
	VATCollected  string `bson:"vat_collected" json:"vat_collected"`
	VATDeductible string `bson:"vat_deductible" json:"vat_deductible"`
	// Expenses maps expense claim categories to charge accounts.
	Expenses map[string]string `bson:"expenses" json:"expenses"`
}

// Journals holds the journal codes.
type Journals struct {
	Sales     string `bson:"sales" json:"sales"`
	Purchases string `bson:"purchases" json:"purchases"`
	Bank      string `bson:"bank" json:"bank"`
	Misc      string `bson:"misc" json:"misc"`
}

// Settings are the finance settings (single document).
type Settings struct {
	VATNumber string `bson:"vat_number" json:"vat_number"`
	// ElectronicAddress is the address of the association in the e-invoicing directory, its SIREN when empty.
	ElectronicAddress    string    `bson:"electronic_address,omitempty" json:"electronic_address,omitempty"`
	LatePenalty          string    `bson:"late_penalty" json:"late_penalty"`
	PaymentTermsDays     int       `bson:"payment_terms_days" json:"payment_terms_days"`
	IBAN                 string    `bson:"iban" json:"iban"`
	BIC                  string    `bson:"bic" json:"bic"`
	VATOnDebits          bool      `bson:"vat_on_debits" json:"vat_on_debits"`
	FiscalYearStartMonth int       `bson:"fiscal_year_start_month" json:"fiscal_year_start_month"`
	Accounts             Accounts  `bson:"accounts" json:"accounts"`
	Journals             Journals  `bson:"journals" json:"journals"`
	UpdatedAt            time.Time `bson:"updated_at" json:"updated_at"`
}

// ExpenseCategories lists the expense claim categories.
var ExpenseCategories = []string{"supplies", "equipment", "travel", "meals", "accommodation", "other"}

// Defaults returns the default settings.
func Defaults() Settings {
	return Settings{
		LatePenalty: defaultLatePenalty, PaymentTermsDays: 30, FiscalYearStartMonth: 1,
		Accounts: Accounts{
			Customers: "411000", Suppliers: "401000", Members: "467000", Bank: "512000", Sales: "706000",
			Purchases: "606000", BankFees: "627000", VATCollected: "445710", VATDeductible: "445660",
			Expenses: map[string]string{
				"supplies": "606400", "equipment": "606300", "travel": "625100", "meals": "625700",
				"accommodation": "625600", "other": "628000",
			},
		},
		Journals: Journals{Sales: "VE", Purchases: "AC", Bank: "BQ", Misc: "OD"},
	}
}

// ExpenseAccount returns the charge account of an expense category.
func (s Settings) ExpenseAccount(category string) string {
	return cmp.Or(s.Accounts.Expenses[category], s.Accounts.Purchases)
}

var (
	accountRe = regexp.MustCompile(`^[0-9]{3,8}[0-9A-Z]{0,12}$`)
	journalRe = regexp.MustCompile(`^[A-Z0-9]{1,8}$`)
)

func compact(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

// normalize trims, fills missing values with defaults and validates s.
func normalize(s *Settings) error {
	def := Defaults()
	f := valid.Fields{}
	s.VATNumber, s.IBAN = compact(s.VATNumber), compact(s.IBAN)
	s.ElectronicAddress = strings.TrimSpace(s.ElectronicAddress)
	f.Check(s.ElectronicAddress == "" || valid.ElectronicAddress(s.ElectronicAddress, ""), "electronic_address", "format")
	s.BIC = strings.ToUpper(strings.TrimSpace(s.BIC))
	s.LatePenalty = cmp.Or(strings.TrimSpace(s.LatePenalty), def.LatePenalty)
	s.FiscalYearStartMonth = cmp.Or(s.FiscalYearStartMonth, 1)
	f.Check(len(s.VATNumber) <= 20, "vat_number", "invalid")
	f.Check(len(s.IBAN) <= 34 && len(s.BIC) <= 11, "iban", "invalid")
	f.Check(len(s.LatePenalty) <= 500, "late_penalty", "invalid")
	f.Check(s.PaymentTermsDays >= 0 && s.PaymentTermsDays <= 60, "payment_terms_days", "invalid")
	f.Check(s.FiscalYearStartMonth >= 1 && s.FiscalYearStartMonth <= 12, "fiscal_year_start_month", "invalid")
	a, da := &s.Accounts, def.Accounts
	for _, p := range []struct {
		v        *string
		def, key string
	}{
		{&a.Customers, da.Customers, "customers"}, {&a.Suppliers, da.Suppliers, "suppliers"},
		{&a.Members, da.Members, "members"}, {&a.Bank, da.Bank, "bank"},
		{&a.Sales, da.Sales, "sales"}, {&a.Purchases, da.Purchases, "purchases"},
		{&a.BankFees, da.BankFees, "bank_fees"}, {&a.VATCollected, da.VATCollected, "vat_collected"},
		{&a.VATDeductible, da.VATDeductible, "vat_deductible"},
	} {
		*p.v = cmp.Or(*p.v, p.def)
		f.Check(accountRe.MatchString(*p.v), "accounts."+p.key, "invalid")
	}
	exp := map[string]string{}
	for _, c := range ExpenseCategories {
		exp[c] = cmp.Or(a.Expenses[c], da.Expenses[c])
		f.Check(accountRe.MatchString(exp[c]), "accounts.expenses."+c, "invalid")
	}
	a.Expenses = exp
	j := &s.Journals
	for _, p := range []struct {
		v   *string
		def string
	}{{&j.Sales, def.Journals.Sales}, {&j.Purchases, def.Journals.Purchases}, {&j.Bank, def.Journals.Bank}, {&j.Misc, def.Journals.Misc}} {
		*p.v = cmp.Or(*p.v, p.def)
		f.Check(journalRe.MatchString(*p.v), "journals", "invalid")
	}
	return f.Err()
}

// Service reads and writes the settings.
type Service struct {
	Store *store.Store
	Clock clock.Func
}

const docID = "main"

// Get returns the stored settings, or the defaults.
func (s *Service) Get(ctx context.Context) (Settings, error) {
	v, found, err := mongox.Get[Settings](ctx, s.Store.Settings, mongox.ByID(docID))
	if err != nil {
		return v, store.Problem(err, "")
	}
	if !found {
		return Defaults(), nil
	}
	_ = normalize(&v)
	return v, nil
}

// keepsYears refuses to move the fiscal years once one is closed: its days would open again in another year.
func (s *Service) keepsYears(ctx context.Context, v Settings) error {
	cur, err := s.Get(ctx)
	if err != nil || cur.FiscalYearStartMonth == v.FiscalYearStartMonth {
		return err
	}
	closed, err := s.Store.AnyClosedYear(ctx)
	if err == nil && closed {
		err = problem.Conflict("fiscal_year_month_locked", "the first month of the fiscal year is fixed once a year is closed")
	}
	return err
}

// Put validates and stores the settings (audited).
func (s *Service) Put(ctx context.Context, v Settings) (Settings, error) {
	if err := normalize(&v); err != nil {
		return v, err
	}
	v.UpdatedAt = s.Clock.Now()
	rec := s.Store.Record(ctx, "finance.settings.update", access.OrganizationARN.String())
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if err := s.keepsYears(ctx, v); err != nil {
			return err
		}
		_, err := s.Store.Settings.ReplaceOne(ctx, mongox.ByID(docID), v, options.Replace().SetUpsert(true))
		return err
	})
	return v, store.Problem(err, "")
}
