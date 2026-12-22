package ledger

import (
	"cmp"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
)

// Aux is an auxiliary (third party) account: customer, supplier or member.
type Aux struct {
	Code  string
	Label string
}

// Piece describes the business document of an entry.
type Piece struct {
	Site     string
	Date     string // YYYY-MM-DD
	Year     int    // fiscal year
	Ref      string
	Label    string
	Source   Source
	Settings settings.Settings
}

func (p Piece) entry(journal, label string) Entry {
	return Entry{SiteID: p.Site, FiscalYear: p.Year, Journal: journal, JournalLabel: label, Date: p.Date,
		PieceRef: p.Ref, PieceDate: p.Date, Label: p.Label, Source: p.Source}
}

// add appends a line, skipping zero amounts; a negative amount moves to the other side.
func (e *Entry) add(account string, aux Aux, label string, debit int64) {
	if debit == 0 {
		return
	}
	l := Line{Account: account, AuxAccount: aux.Code, AuxLabel: aux.Label, Label: label}
	if debit > 0 {
		l.DebitCents = debit
	} else {
		l.CreditCents = -debit
	}
	e.Lines = append(e.Lines, l)
}

func sign(credit bool) int64 {
	if credit {
		return -1
	}
	return 1
}

// Sale is the sales journal entry of an issued invoice (credit = true for a credit note):
// customer debit (TTC), sales credit per VAT rate (HT), collected VAT credit per rate.
func Sale(p Piece, customer Aux, t money.Totals, credit bool) Entry {
	s := p.Settings
	e := p.entry(s.Journals.Sales, "Ventes")
	k := sign(credit)
	e.add(s.Accounts.Customers, customer, p.Label, k*t.GrossCents)
	for _, b := range t.Breakdown {
		e.add(s.Accounts.Sales, Aux{}, p.Label+" HT "+money.Rate(b.RateBP), -k*b.BaseCents)
		e.add(s.Accounts.VATCollected, Aux{}, p.Label+" TVA "+money.Rate(b.RateBP), -k*b.VATCents)
	}
	return e
}

// Purchase is the purchases journal entry of a supplier invoice: charge debit per rate (HT),
// deductible VAT debit, supplier credit (TTC).
func Purchase(p Piece, supplier Aux, t money.Totals, account string) Entry {
	s := p.Settings
	e := p.entry(s.Journals.Purchases, "Achats")
	account = cmp.Or(account, s.Accounts.Purchases)
	for _, b := range t.Breakdown {
		e.add(account, Aux{}, p.Label+" HT "+money.Rate(b.RateBP), b.BaseCents)
	}
	e.add(s.Accounts.VATDeductible, Aux{}, p.Label+" TVA", t.VATCents)
	e.add(s.Accounts.Suppliers, supplier, p.Label, -t.GrossCents)
	return e
}

// Expense is the entry of an approved expense claim: charge debit (HT), deductible VAT debit,
// member credit (TTC, owed to the requester).
func Expense(p Piece, member Aux, category string, grossCents, vatCents int64) Entry {
	s := p.Settings
	e := p.entry(s.Journals.Misc, "Opérations diverses")
	e.add(s.ExpenseAccount(category), Aux{}, p.Label, grossCents-vatCents)
	e.add(s.Accounts.VATDeductible, Aux{}, p.Label+" TVA", vatCents)
	e.add(s.Accounts.Members, member, p.Label, -grossCents)
	return e
}

// Settlement is one counterpart of a bank movement.
type Settlement struct {
	Account     string
	Aux         Aux
	Label       string
	AmountCents int64
	// Project is the project of the settled document (payment read scoping); not posted.
	Project string
}

// Bank is the bank journal entry of a payment. For an incoming payment the bank is debited with
// amountCents, bank fees debited with feesCents and each settlement credited (their sum is
// amount + fees); for an outgoing payment the bank is credited and settlements debited.
func Bank(p Piece, amountCents, feesCents int64, incoming bool, settlements []Settlement) Entry {
	s := p.Settings
	e := p.entry(s.Journals.Bank, "Banque")
	k := sign(!incoming)
	e.add(s.Accounts.Bank, Aux{}, p.Label, k*amountCents)
	e.add(s.Accounts.BankFees, Aux{}, p.Label+" frais", feesCents)
	for _, st := range settlements {
		e.add(st.Account, st.Aux, st.Label, -k*st.AmountCents)
	}
	return e
}
