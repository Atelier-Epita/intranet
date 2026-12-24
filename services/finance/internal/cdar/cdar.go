// Package cdar writes and reads the lifecycle messages of the French e-invoicing reform: UN/CEFACT
// CDAR D22B documents under the rules of AFNOR XP Z12-012 (checked with the FNFE-MPE Schematron by
// the lifecycle test of the validation tag).
package cdar

import (
	"encoding/xml"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Lifecycle statuses (MDT-105) handled by name; the others are only shown.
const (
	StatusReceived  = "202"
	StatusTaken     = "204"
	StatusApproved  = "205"
	StatusDisputed  = "207"
	StatusRefused   = "210"
	StatusCollected = "212"
	StatusRejected  = "213"
)

// Event is a lifecycle status of an invoice.
type Event struct {
	// ID identifies the message, so that it is recorded once.
	ID      string    `bson:"id" json:"-"`
	Code    string    `bson:"code" json:"code"`
	At      time.Time `bson:"at" json:"at"`
	Reason  string    `bson:"reason,omitempty" json:"reason,omitempty"`
	Message string    `bson:"message,omitempty" json:"message,omitempty"`
	// Outgoing marks the statuses sent by the Atelier.
	Outgoing bool `bson:"outgoing,omitempty" json:"outgoing,omitempty"`
}

// Roles of a party (UNCL 3035).
const (
	RoleSeller = "SE"
	RoleBuyer  = "BY"
)

// Party is the issuer or recipient of a message.
type Party struct {
	SIREN string
	Name  string
	Role  string
	// Address is the address in the e-invoicing directory (recipients only).
	Address string
}

// Amount is an amount collected, VAT included, at a VAT rate.
type Amount struct {
	Cents  int64
	RateBP int
}

// Message is a status given by the Atelier on an invoice it issued or received.
type Message struct {
	ID      string
	Created time.Time
	Issuer  Party
	// Recipient is the other party, when it has an address in the directory.
	Recipient *Party
	// State also sends the message to the tax administration.
	State bool
	// Number, TypeCode, IssueDate and SellerSIREN identify the invoice.
	Number      string
	TypeCode    string
	IssueDate   time.Time
	SellerSIREN string
	Event       Event
	Amounts     []Amount
}

// labels gives the name (MDT-106) and the UNTDID 4405 code (MDT-88) of the statuses the Atelier sends.
var labels = map[string][2]string{
	StatusTaken: {"Prise_en_charge", "45"}, StatusApproved: {"Approuvée", "1"}, StatusDisputed: {"En_litige", "46"},
	StatusRefused: {"Refusée", "50"}, StatusCollected: {"Encaissée", "47"},
}

// DisputeReasons and RefusalReasons list the reason codes (MDT-113) allowed with a dispute and a refusal.
var (
	RefusalReasons = []string{"TX_TVA_ERR", "MONTANTTOTAL_ERR", "CALCUL_ERR", "NON_CONFORME", "DOUBLON", "DEST_ERR",
		"TRANSAC_INC", "EMMET_INC", "CONTRAT_TERM", "DOUBLE_FACT", "CMD_ERR", "ADR_ERR", "REF_CT_ABSENT"}
	DisputeReasons = append([]string{"AUTRE", "COORD_BANC_ERR", "PU_ERR", "REM_ERR", "QTE_ERR", "ART_ERR", "MODPAI_ERR",
		"QUALITE_ERR", "LIVR_INCOMP"}, RefusalReasons...)
)

// ValidReason reports whether reason may come with a status.
func ValidReason(status, reason string) bool {
	switch status {
	case StatusRefused:
		return slices.Contains(RefusalReasons, reason)
	case StatusDisputed:
		return slices.Contains(DisputeReasons, reason)
	}
	return reason == ""
}

const (
	stampFormat = "20060102150405"
	dayFormat   = "20060102"
)

type builder struct{ strings.Builder }

func (b *builder) leaf(tag, value string, attrs ...string) {
	if value == "" {
		return
	}
	b.WriteString("<" + tag)
	for i := 0; i+1 < len(attrs); i += 2 {
		b.WriteString(" " + attrs[i] + `="` + attrs[i+1] + `"`)
	}
	b.WriteString(">")
	_ = xml.EscapeText(b, []byte(value))
	b.WriteString("</" + tag + ">")
}

func (b *builder) wrap(tag string, fn func()) {
	b.WriteString("<" + tag + ">")
	fn()
	b.WriteString("</" + tag + ">")
}

func (b *builder) stamp(tag string, t time.Time) {
	b.wrap(tag, func() { b.leaf("udt:DateTimeString", t.Format(stampFormat), "format", "204") })
}

func (b *builder) party(tag string, p Party) {
	b.wrap(tag, func() {
		b.leaf("ram:GlobalID", p.SIREN, "schemeID", "0002")
		b.leaf("ram:Name", p.Name)
		b.leaf("ram:RoleCode", p.Role)
		if p.Address != "" {
			b.wrap("ram:URIUniversalCommunication", func() { b.leaf("ram:URIID", p.Address, "schemeID", "0225") })
		}
	})
}

// XML returns the CDAR document of m.
func XML(m Message) []byte {
	b, label := &builder{}, labels[m.Event.Code]
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<rsm:CrossDomainAcknowledgementAndResponse` +
		` xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100"` +
		` xmlns:qdt="urn:un:unece:uncefact:data:standard:QualifiedDataType:100"` +
		` xmlns:ram="urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100"` +
		` xmlns:udt="urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100">`)
	b.wrap("rsm:ExchangedDocumentContext", func() {
		if m.Recipient != nil { // left out for the administration alone (BR-FR-CDV-CL-01)
			b.wrap("ram:BusinessProcessSpecifiedDocumentContextParameter", func() { b.leaf("ram:ID", "REGULATED") })
		}
		b.wrap("ram:GuidelineSpecifiedDocumentContextParameter", func() { b.leaf("ram:ID", "urn.cpro.gouv.fr:1p0:CDV:invoice") })
	})
	b.wrap("rsm:ExchangedDocument", func() {
		b.leaf("ram:ID", m.ID)
		b.leaf("ram:Name", m.Number+"_"+m.Event.Code)
		b.stamp("ram:IssueDateTime", m.Created)
		b.wrap("ram:SenderTradeParty", func() { b.leaf("ram:RoleCode", "WK") })
		b.party("ram:IssuerTradeParty", m.Issuer)
		if m.Recipient != nil {
			b.party("ram:RecipientTradeParty", *m.Recipient)
		}
		if m.State {
			b.wrap("ram:RecipientTradeParty", func() {
				b.leaf("ram:GlobalID", "0000", "schemeID", "0238")
				b.leaf("ram:Name", "PPF")
				b.leaf("ram:RoleCode", "DFH")
			})
		}
	})
	b.wrap("rsm:AcknowledgementDocument", func() {
		b.wrap("ram:MultipleReferencesIndicator", func() { b.leaf("udt:Indicator", "false") })
		b.leaf("ram:TypeCode", "23")
		b.stamp("ram:IssueDateTime", m.Event.At)
		b.wrap("ram:ReferenceReferencedDocument", func() {
			b.leaf("ram:IssuerAssignedID", m.Number)
			b.leaf("ram:StatusCode", label[1])
			b.leaf("ram:TypeCode", m.TypeCode)
			b.wrap("ram:FormattedIssueDateTime", func() { b.leaf("qdt:DateTimeString", m.IssueDate.Format(dayFormat), "format", "102") })
			b.leaf("ram:ProcessConditionCode", m.Event.Code)
			b.leaf("ram:ProcessCondition", label[0])
			b.wrap("ram:IssuerTradeParty", func() { b.leaf("ram:GlobalID", m.SellerSIREN, "schemeID", "0002") })
			b.details(m)
		})
	})
	b.WriteString("</rsm:CrossDomainAcknowledgementAndResponse>")
	return []byte(b.String())
}

// details writes the reason and the amounts of a status.
func (b *builder) details(m Message) {
	if m.Event.Reason == "" && len(m.Amounts) == 0 {
		return
	}
	b.wrap("ram:SpecifiedDocumentStatus", func() {
		b.leaf("ram:ReasonCode", m.Event.Reason)
		b.leaf("ram:Reason", m.Event.Message)
		b.leaf("ram:SequenceNumeric", "1")
		for _, a := range m.Amounts {
			b.wrap("ram:SpecifiedDocumentCharacteristic", func() {
				b.leaf("ram:TypeCode", "MEN")
				b.leaf("ram:ValueAmount", money.Decimal(a.Cents), "currencyID", "EUR")
				b.leaf("ram:ValuePercent", money.RateDecimal(a.RateBP))
			})
		}
	})
}

// Received is a status read from a message of the platform.
type Received struct {
	// Number is the number of the invoice, SellerSIREN the SIREN of its seller.
	Number      string
	SellerSIREN string
	Event       Event
}

type document struct {
	XMLName  xml.Name `xml:"CrossDomainAcknowledgementAndResponse"`
	Exchange struct {
		ID string `xml:"ID"`
	} `xml:"ExchangedDocument"`
	Ack []struct {
		At   string `xml:"IssueDateTime>DateTimeString"`
		Refs []struct {
			Number    string   `xml:"IssuerAssignedID"`
			Condition string   `xml:"ProcessConditionCode"`
			Issuer    []string `xml:"IssuerTradeParty>GlobalID"`
			Status    []struct {
				Code   string   `xml:"ReasonCode"`
				Reason []string `xml:"Reason"`
			} `xml:"SpecifiedDocumentStatus"`
		} `xml:"ReferenceReferencedDocument"`
	} `xml:"AcknowledgementDocument"`
}

// ErrInvalid is returned for a document that is not a lifecycle message.
var ErrInvalid = errors.New("cdar: invalid lifecycle message")

// Parse reads the statuses of a CDAR document. Dates have no zone in it: they are read in tz.
func Parse(data []byte, tz *time.Location) ([]Received, error) {
	var d document
	if err := xml.Unmarshal(data, &d); err != nil {
		return nil, errors.Join(ErrInvalid, err)
	}
	var out []Received
	for _, a := range d.Ack {
		at, err := time.ParseInLocation(stampFormat, strings.TrimSpace(a.At), tz)
		if err != nil {
			return nil, errors.Join(ErrInvalid, err)
		}
		for _, r := range a.Refs {
			rec := Received{Number: strings.TrimSpace(r.Number), Event: Event{ID: d.Exchange.ID + "#" + r.Condition,
				Code: strings.TrimSpace(r.Condition), At: at.UTC()}}
			if len(r.Issuer) > 0 {
				rec.SellerSIREN = strings.TrimSpace(r.Issuer[0])
			}
			if len(r.Status) > 0 {
				rec.Event.Reason = strings.TrimSpace(r.Status[0].Code)
				rec.Event.Message = strings.TrimSpace(strings.Join(r.Status[0].Reason, " "))
			}
			if rec.Number != "" && rec.Event.Code != "" {
				out = append(out, rec)
			}
		}
	}
	if len(out) == 0 {
		return nil, ErrInvalid
	}
	return out, nil
}
