// Package party implements customers and suppliers. The identity of individuals (kind
// particulier: name, address, emails, phone) is encrypted with a per-party key, in the stored
// document and in events; names are searchable through a keyed blind index.
package party

import (
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Roles of a party.
const (
	RoleCustomer = "customer"
	RoleSupplier = "supplier"
)

// Kinds.
const (
	KindCompany        = "entreprise"
	KindIndividual     = "particulier"
	KindAdministration = "administration"
)

// Address is a postal address.
type Address struct {
	Line1      string `bson:"line1" json:"line1"`
	Line2      string `bson:"line2,omitempty" json:"line2,omitempty"`
	PostalCode string `bson:"postal_code" json:"postal_code"`
	City       string `bson:"city" json:"city"`
	Country    string `bson:"country" json:"country"`
}

// Lines returns the address as printable lines.
func (a Address) Lines() []string {
	out := []string{}
	for _, l := range []string{a.Line1, a.Line2, strings.TrimSpace(a.PostalCode + " " + a.City)} {
		if l != "" {
			out = append(out, l)
		}
	}
	if a.Country != "" && a.Country != "FR" {
		out = append(out, a.Country)
	}
	return out
}

// Party is a customer or supplier. For individuals (Sealed) the identity fields hold sealed
// values in the store; the API serves them decrypted.
type Party struct {
	ID               string     `bson:"_id" json:"id"`
	Version          int64      `bson:"version" json:"version"`
	Kind             string     `bson:"kind" json:"kind"`
	Name             string     `bson:"name" json:"name"`
	SIREN            string     `bson:"siren,omitempty" json:"siren,omitempty"`
	SIRET            string     `bson:"siret,omitempty" json:"siret,omitempty"`
	VATNumber        string     `bson:"vat_number,omitempty" json:"vat_number,omitempty"`
	Address          Address    `bson:"address" json:"address"`
	Emails           []string   `bson:"emails" json:"emails"`
	Phone            string     `bson:"phone,omitempty" json:"phone,omitempty"`
	UserID           string     `bson:"user_id,omitempty" json:"user_id,omitempty"`
	PaymentTermsDays *int       `bson:"payment_terms_days,omitempty" json:"payment_terms_days,omitempty"`
	Notes            string     `bson:"notes,omitempty" json:"notes,omitempty"`
	AccountCode      string     `bson:"account_code" json:"account_code"`
	Sealed           bool       `bson:"sealed" json:"-"`
	SearchTerms      []string   `bson:"search_terms" json:"-"`
	CreatedBy        string     `bson:"created_by" json:"created_by"`
	CreatedAt        time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt        *time.Time `bson:"deleted_at" json:"-"`
}

// Professional reports whether the party is a company or an administration (B2B mentions).
func (p Party) Professional() bool { return p.Kind != KindIndividual }

// Input holds the editable fields of a party.
type Input struct {
	Kind             string   `json:"kind"`
	Name             string   `json:"name"`
	SIREN            string   `json:"siren"`
	SIRET            string   `json:"siret"`
	VATNumber        string   `json:"vat_number"`
	Address          Address  `json:"address"`
	Emails           []string `json:"emails"`
	Phone            string   `json:"phone"`
	UserID           string   `json:"user_id"`
	PaymentTermsDays *int     `json:"payment_terms_days"`
	Notes            string   `json:"notes"`
}

var (
	digitsRe  = regexp.MustCompile(`^[0-9]+$`)
	vatRe     = regexp.MustCompile(`^[A-Z]{2}[0-9A-Z]{2,13}$`)
	countryRe = regexp.MustCompile(`^[A-Z]{2}$`)
	phoneRe   = regexp.MustCompile(`^\+?[0-9 ().-]{6,24}$`)
	userRe    = regexp.MustCompile(`^[0-9a-f-]{36}$`)
)

func compact(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

// normalize trims and validates in (customer-only fields are rejected for suppliers).
func normalize(in *Input, role string) error {
	f := map[string]string{}
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	in.Name, in.Notes, in.Phone = strings.TrimSpace(in.Name), strings.TrimSpace(in.Notes), strings.TrimSpace(in.Phone)
	in.SIREN, in.SIRET, in.VATNumber = compact(in.SIREN), compact(in.SIRET), compact(in.VATNumber)
	a := &in.Address
	a.Line1, a.Line2 = strings.TrimSpace(a.Line1), strings.TrimSpace(a.Line2)
	a.PostalCode, a.City, a.Country = strings.TrimSpace(a.PostalCode), strings.TrimSpace(a.City), compact(a.Country)
	if a.Country == "" {
		a.Country = "FR"
	}
	check(in.Kind == KindCompany || in.Kind == KindIndividual || in.Kind == KindAdministration, "kind", "oneof")
	check(in.Name != "" && len([]rune(in.Name)) <= 200, "name", "required")
	check(in.SIREN == "" || (len(in.SIREN) == 9 && digitsRe.MatchString(in.SIREN)), "siren", "format")
	check(in.SIRET == "" || (len(in.SIRET) == 14 && digitsRe.MatchString(in.SIRET)), "siret", "format")
	if in.SIREN == "" && len(in.SIRET) == 14 {
		in.SIREN = in.SIRET[:9]
	}
	check(in.VATNumber == "" || vatRe.MatchString(in.VATNumber), "vat_number", "format")
	check(len(a.Line1) <= 200 && len(a.Line2) <= 200 && len(a.PostalCode) <= 16 && len(a.City) <= 100, "address", "max")
	check(countryRe.MatchString(a.Country), "address.country", "format")
	check(len(in.Emails) <= 5, "emails", "max")
	for i, e := range in.Emails {
		in.Emails[i] = strings.TrimSpace(e)
		_, err := mail.ParseAddress(in.Emails[i])
		check(err == nil && len(in.Emails[i]) <= 200, "emails", "email")
	}
	if in.Emails == nil {
		in.Emails = []string{}
	}
	check(in.Phone == "" || phoneRe.MatchString(in.Phone), "phone", "format")
	check(in.UserID == "" || (role == RoleCustomer && userRe.MatchString(in.UserID)), "user_id", "invalid")
	check(in.PaymentTermsDays == nil || (*in.PaymentTermsDays >= 0 && *in.PaymentTermsDays <= 60), "payment_terms_days", "range")
	check(len([]rune(in.Notes)) <= 2000, "notes", "max")
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// apply copies the input fields onto p.
func (p *Party) apply(in Input) {
	p.Kind, p.Name, p.SIREN, p.SIRET, p.VATNumber = in.Kind, in.Name, in.SIREN, in.SIRET, in.VATNumber
	p.Address, p.Emails, p.Phone, p.UserID = in.Address, in.Emails, in.Phone, in.UserID
	p.PaymentTermsDays, p.Notes = in.PaymentTermsDays, in.Notes
	p.Sealed = in.Kind == KindIndividual
}
