package testenv

import (
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Document returns a realistic invoice to render.
func Document() doc.Document {
	lines := []money.Line{
		{Description: "Découpe laser contreplaqué 3 mm", Quantity: 2500, Unit: "h", UnitPriceCents: 4500, VATRateBP: 2000},
		{Description: "Plaque PMMA 600×400 — " + strings.Repeat("longue description ", 12), Quantity: 3000, UnitPriceCents: 1890, VATRateBP: 2000, DiscountBP: 1000},
		{Description: "Livre technique", Quantity: 1000, UnitPriceCents: 3200, VATRateBP: 550},
		{Description: "Formation (exonérée)", Quantity: 1000, UnitPriceCents: 15000, VATRateBP: 0},
	}
	return doc.Document{
		TypeCode: doc.TypeInvoice, Title: "FACTURE", Number: "F-PARIS-2026-0001",
		IssueDate: time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC), DueDate: time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC),
		ServiceDate: "07/10/2026", Subject: "Prestations atelier",
		Seller: doc.Party{Name: "Atelier EPITA", SIRET: "12345678900012", VATNumber: "FR12123456789",
			Line1: "14-16 rue Voltaire", PostalCode: "94270", City: "Le Kremlin-Bicêtre", Country: "FR", Email: "tresorerie@example.org"},
		Buyer: doc.Party{Name: "ACME & Fils <SAS>", SIRET: "98765432100018", VATNumber: "FR45987654321",
			Line1: "1 avenue des Champs", PostalCode: "75008", City: "Paris", Country: "FR"},
		Lines: lines, Totals: money.Compute(lines), Notes: "Merci pour votre confiance.",
		Mentions: []doc.Note{
			{Code: doc.NoteDiscount, Text: "Paiement à 30 jours. Pas d'escompte pour paiement anticipé."},
			{Code: doc.NotePenalty, Text: "Pénalités de retard : 3 fois le taux d'intérêt légal."},
			{Code: doc.NoteRecovery, Text: "Indemnité forfaitaire pour frais de recouvrement : 40 €."},
		},
		VATExemptionReason: "Exonération article 261-4-4° du CGI",
		IBAN:               "FR7630006000011234567890189", BIC: "AGRIFRPP",
	}
}
