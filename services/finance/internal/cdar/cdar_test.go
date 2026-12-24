package cdar_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/cdar"
)

func paris(t *testing.T) *time.Location {
	t.Helper()
	tz, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	return tz
}

func TestRoundTrip(t *testing.T) {
	tz := paris(t)
	at := time.Date(2026, 10, 8, 14, 30, 0, 0, tz)
	x := cdar.XML(cdar.Message{ID: "M1", Created: at, State: true,
		Issuer:    cdar.Party{SIREN: "200000008", Name: "Le client & fils", Role: cdar.RoleBuyer},
		Recipient: &cdar.Party{SIREN: "100000009", Name: "Le vendeur", Role: cdar.RoleSeller, Address: "100000009_LIFECYCLE"},
		Number:    "F1", TypeCode: "380", IssueDate: at, SellerSIREN: "100000009",
		Event: cdar.Event{Code: cdar.StatusRefused, At: at, Reason: "DOUBLON", Message: "Déjà <reçue>"}})
	for _, want := range []string{"Le client &amp; fils", `<ram:URIID schemeID="0225">100000009_LIFECYCLE</ram:URIID>`, "<ram:RoleCode>DFH</ram:RoleCode>",
		"<ram:StatusCode>50</ram:StatusCode>", `<udt:DateTimeString format="204">20261008143000</udt:DateTimeString>`} {
		if !strings.Contains(string(x), want) {
			t.Errorf("missing %s in %s", want, x)
		}
	}
	got, err := cdar.Parse(x, tz)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	r := got[0]
	if r.Number != "F1" || r.SellerSIREN != "100000009" || r.Event.ID != "M1#210" || r.Event.Code != cdar.StatusRefused ||
		r.Event.Reason != "DOUBLON" || r.Event.Message != "Déjà <reçue>" || !r.Event.At.Equal(at) {
		t.Errorf("parsed %+v", r)
	}
}

func TestAmounts(t *testing.T) {
	x := string(cdar.XML(cdar.Message{ID: "M2", State: true, Number: "F2", TypeCode: "380",
		Event: cdar.Event{Code: cdar.StatusCollected}, Amounts: []cdar.Amount{{Cents: 10800, RateBP: 2000}, {Cents: 3376, RateBP: 550}}}))
	if strings.Count(x, "<ram:RecipientTradeParty>") != 1 || !strings.Contains(x, "Encaissée") || strings.Contains(x, "ReasonCode") || strings.Contains(x, "BusinessProcess") ||
		!strings.Contains(x, `<ram:ValueAmount currencyID="EUR">33.76</ram:ValueAmount><ram:ValuePercent>5.50</ram:ValuePercent>`) {
		t.Error(x)
	}
}

func TestParseInvalid(t *testing.T) {
	const root = `<CrossDomainAcknowledgementAndResponse>`
	for _, s := range []string{"", "<Invoice/>", root + "</CrossDomainAcknowledgementAndResponse>",
		root + "<AcknowledgementDocument><IssueDateTime><DateTimeString>hier</DateTimeString></IssueDateTime></AcknowledgementDocument></CrossDomainAcknowledgementAndResponse>"} {
		if _, err := cdar.Parse([]byte(s), time.UTC); !errors.Is(err, cdar.ErrInvalid) {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestValidReason(t *testing.T) {
	for _, c := range []struct {
		status, reason string
		want           bool
	}{{cdar.StatusRefused, "DOUBLON", true}, {cdar.StatusRefused, "", false}, {cdar.StatusRefused, "AUTRE", false},
		{cdar.StatusDisputed, "AUTRE", true}, {cdar.StatusDisputed, "nope", false}, {cdar.StatusApproved, "", true}, {cdar.StatusApproved, "DOUBLON", false}} {
		if got := cdar.ValidReason(c.status, c.reason); got != c.want {
			t.Errorf("%s %q: %v", c.status, c.reason, got)
		}
	}
}
