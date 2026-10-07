// Package settings holds the finance settings (seller tax details, invoicing defaults and the
// accounting mapping) and the seller identity read from the authz organisation settings.
package settings

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// DefaultLatePenalty is the legal minimum late payment penalty mention.
const DefaultLatePenalty = "Taux d'intérêt appliqué par la BCE à son opération de refinancement la plus récente, majoré de 10 points"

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
	VATNumber            string    `bson:"vat_number" json:"vat_number"`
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
var ExpenseCategories = []string{"fournitures", "materiel", "transport", "repas", "hebergement", "autre"}

// Defaults returns the default settings.
func Defaults() Settings {
	return Settings{
		LatePenalty: DefaultLatePenalty, PaymentTermsDays: 30, FiscalYearStartMonth: 1,
		Accounts: Accounts{
			Customers: "411000", Suppliers: "401000", Members: "467000", Bank: "512000", Sales: "706000",
			Purchases: "606000", BankFees: "627000", VATCollected: "445710", VATDeductible: "445660",
			Expenses: map[string]string{
				"fournitures": "606400", "materiel": "606300", "transport": "625100", "repas": "625700",
				"hebergement": "625600", "autre": "628000",
			},
		},
		Journals: Journals{Sales: "VE", Purchases: "AC", Bank: "BQ", Misc: "OD"},
	}
}

// ExpenseAccount returns the charge account of an expense category.
func (s Settings) ExpenseAccount(category string) string {
	if a := s.Accounts.Expenses[category]; a != "" {
		return a
	}
	return s.Accounts.Purchases
}

var (
	accountRe = regexp.MustCompile(`^[0-9]{3,8}[0-9A-Z]{0,12}$`)
	journalRe = regexp.MustCompile(`^[A-Z0-9]{1,8}$`)
)

// normalize trims, fills missing values with defaults and validates s.
func normalize(s *Settings) error {
	def := Defaults()
	f := map[string]string{}
	s.VATNumber = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s.VATNumber), " ", ""))
	s.IBAN = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s.IBAN), " ", ""))
	s.BIC = strings.ToUpper(strings.TrimSpace(s.BIC))
	s.LatePenalty = strings.TrimSpace(s.LatePenalty)
	if s.LatePenalty == "" {
		s.LatePenalty = def.LatePenalty
	}
	check := func(ok bool, key string) {
		if !ok {
			f[key] = "invalid"
		}
	}
	check(len(s.VATNumber) <= 20, "vat_number")
	check(len(s.IBAN) <= 34 && len(s.BIC) <= 11, "iban")
	check(len(s.LatePenalty) <= 500, "late_penalty")
	check(s.PaymentTermsDays >= 0 && s.PaymentTermsDays <= 60, "payment_terms_days")
	if s.FiscalYearStartMonth == 0 {
		s.FiscalYearStartMonth = 1
	}
	check(s.FiscalYearStartMonth >= 1 && s.FiscalYearStartMonth <= 12, "fiscal_year_start_month")
	a := &s.Accounts
	for _, p := range []struct {
		v   *string
		d   string
		key string
	}{
		{&a.Customers, def.Accounts.Customers, "customers"}, {&a.Suppliers, def.Accounts.Suppliers, "suppliers"},
		{&a.Members, def.Accounts.Members, "members"}, {&a.Bank, def.Accounts.Bank, "bank"},
		{&a.Sales, def.Accounts.Sales, "sales"}, {&a.Purchases, def.Accounts.Purchases, "purchases"},
		{&a.BankFees, def.Accounts.BankFees, "bank_fees"}, {&a.VATCollected, def.Accounts.VATCollected, "vat_collected"},
		{&a.VATDeductible, def.Accounts.VATDeductible, "vat_deductible"},
	} {
		if *p.v == "" {
			*p.v = p.d
		}
		check(accountRe.MatchString(*p.v), "accounts."+p.key)
	}
	exp := map[string]string{}
	for _, c := range ExpenseCategories {
		exp[c] = def.Accounts.Expenses[c]
		if v := a.Expenses[c]; v != "" {
			exp[c] = v
		}
		check(accountRe.MatchString(exp[c]), "accounts.expenses."+c)
	}
	a.Expenses = exp
	j := &s.Journals
	for _, p := range []struct{ v, d *string }{{&j.Sales, &def.Journals.Sales}, {&j.Purchases, &def.Journals.Purchases},
		{&j.Bank, &def.Journals.Bank}, {&j.Misc, &def.Journals.Misc}} {
		if *p.v == "" {
			*p.v = *p.d
		}
		check(journalRe.MatchString(*p.v), "journals")
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// Service reads and writes the settings.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

const docID = "main"

// Get returns the stored settings, or the defaults.
func (s *Service) Get(ctx context.Context) (Settings, error) {
	v, found, err := store.Get[Settings](ctx, s.Store.Settings, store.ByID(docID))
	if err != nil {
		return v, problem.Unavailable("finance store unavailable").Wrap(err)
	}
	if !found {
		return Defaults(), nil
	}
	_ = normalize(&v)
	return v, nil
}

// Put validates and stores the settings (audited).
func (s *Service) Put(ctx context.Context, v Settings) (Settings, error) {
	if err := normalize(&v); err != nil {
		return v, err
	}
	v.UpdatedAt = time.Now().UTC()
	if s.Now != nil {
		v.UpdatedAt = s.Now().UTC()
	}
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		_, err := s.Store.Settings.ReplaceOne(ctx, store.ByID(docID), v, options.Replace().SetUpsert(true))
		return store.Effects{Audit: []audit.Record{store.Record(ctx, "finance.settings.update", access.OrganizationARN.String())}}, err
	})
	if err != nil {
		return v, problem.Unavailable("finance store unavailable").Wrap(err)
	}
	return v, nil
}
