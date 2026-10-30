package catalog

// texts holds the French and English templates of every type (text/template, params as fields).
// Helpers: date (RFC 3339 → localised date), money (cents → localised euros).
var texts = map[string]map[string]Text{
	BorrowingDueSoon: {
		"fr": {"Emprunt à rendre bientôt", "Votre emprunt ({{.items}} objet(s)) est à rendre le {{date .due_at}}."},
		"en": {"Borrowing due soon", "Your borrowing ({{.items}} item(s)) is due on {{date .due_at}}."},
	},
	BorrowingOverdue: {
		"fr": {"Emprunt en retard", "Votre emprunt ({{.items}} objet(s)) devait être rendu le {{date .due_at}}. Merci de le rapporter."},
		"en": {"Borrowing overdue", "Your borrowing ({{.items}} item(s)) was due on {{date .due_at}}. Please bring it back."},
	},
	BorrowingApproval: {
		"fr": {"Emprunt à valider", "Une fiche d'emprunt signée attend une validation."},
		"en": {"Borrowing awaiting approval", "A signed borrowing sheet is waiting for approval."},
	},
	InventoryStockLow: {
		"fr": {"Stock bas", "Un consommable est passé sous son seuil d'alerte : {{.quantity}} {{.unit}} restant(s) (seuil {{.threshold}})."},
		"en": {"Low stock", "A consumable fell below its alert threshold: {{.quantity}} {{.unit}} left (threshold {{.threshold}})."},
	},
	InventoryIssue: {
		"fr": {"Problème signalé", "Un problème a été signalé : {{.title}}"},
		"en": {"Issue reported", "An issue was reported: {{.title}}"},
	},
	InventoryMaintenance: {
		"fr": {"Maintenance à faire", "Une tâche de maintenance est due depuis le {{date .due_at}}."},
		"en": {"Maintenance due", "A maintenance task is due since {{date .due_at}}."},
	},
	FinancePurchaseReq: {
		"fr": {"Demande d'achat à approuver", "Une demande d'achat de {{money .amount_cents}} attend votre approbation."},
		"en": {"Purchase request to approve", "A purchase request of {{money .amount_cents}} is waiting for your approval."},
	},
	FinancePurchaseDone: {
		"fr": {"Demande d'achat {{if eq .decision \"approved\"}}approuvée{{else}}refusée{{end}}", "Votre demande d'achat de {{money .amount_cents}} a été {{if eq .decision \"approved\"}}approuvée{{else}}refusée{{end}}."},
		"en": {"Purchase request {{.decision}}", "Your purchase request of {{money .amount_cents}} was {{.decision}}."},
	},
	FinanceExpenseReq: {
		"fr": {"Note de frais à approuver", "Une note de frais de {{money .amount_cents}} attend votre approbation."},
		"en": {"Expense claim to approve", "An expense claim of {{money .amount_cents}} is waiting for your approval."},
	},
	FinanceExpenseDone: {
		"fr": {"Note de frais {{if eq .decision \"approved\"}}approuvée{{else}}refusée{{end}}", "Votre note de frais de {{money .amount_cents}} a été {{if eq .decision \"approved\"}}approuvée{{else}}refusée{{end}}."},
		"en": {"Expense claim {{.decision}}", "Your expense claim of {{money .amount_cents}} was {{.decision}}."},
	},
	FinanceInvoicePaid: {
		"fr": {"Facture payée", "La facture {{.number}} a été entièrement payée."},
		"en": {"Invoice paid", "Invoice {{.number}} has been paid in full."},
	},
	BankConsentExpiring: {
		"fr": {"Accès bancaire bientôt expiré", "Le consentement de la connexion bancaire {{.provider}} expire le {{date .expires_at}}. Renouvelez-le pour continuer la synchronisation."},
		"en": {"Bank access expiring", "The consent of the {{.provider}} bank connection expires on {{date .expires_at}}. Renew it to keep synchronising."},
	},
	BankConsentExpired: {
		"fr": {"Accès bancaire expiré", "Le consentement de la connexion bancaire {{.provider}} a expiré : la synchronisation est arrêtée."},
		"en": {"Bank access expired", "The consent of the {{.provider}} bank connection expired: synchronisation stopped."},
	},
	MembersBlameReceived: {
        "fr": {"Un blâme vous a été attribué", "Vous avez reçu un blâme de l'Atelier. Votre compteur est désormais de {{.count}}. Vous pouvez consulter votre fiche dans l'intranet."},
        "en": {"A warning has been issued to you", "You have received a warning from the Atelier. Your current count is {{.count}}. You can view your record on the intranet."},
    },
	MembersTrainingExpiry: {
		"fr": {"Formation bientôt expirée", "Votre formation « {{.training}} » expire le {{date .expires_at}}."},
		"en": {"Training expiring", "Your \"{{.training}}\" training expires on {{date .expires_at}}."},
	},
	ProjectsMemberAdded: {
		"fr": {"Ajout à un projet", "Vous avez été ajouté(e) à un projet{{with .name}} : {{.}}{{end}}."},
		"en": {"Added to a project", "You were added to a project{{with .name}}: {{.}}{{end}}."},
	},
	EventsPublicCreated: {
		"fr": {"Nouvel événement : {{.title}}", "Un nouvel événement public commence le {{date .starts_at}}."},
		"en": {"New event: {{.title}}", "A new public event starts on {{date .starts_at}}."},
	},
	MonitoringAlert: {
		"fr": {"{{if eq .status \"resolved\"}}Alerte résolue{{else}}Alerte{{end}} : {{.alertname}}", "{{.summary}}{{with .instance}} ({{.}}){{end}}"},
		"en": {"{{if eq .status \"resolved\"}}Alert resolved{{else}}Alert{{end}}: {{.alertname}}", "{{.summary}}{{with .instance}} ({{.}}){{end}}"},
	},
	Broadcast: {
		"fr": {"{{.title}}", "{{.body}}"},
		"en": {"{{.title}}", "{{.body}}"},
	},
	WebhookTest: {
		"fr": {"Test de webhook", "Ceci est une notification de test de l'intranet de l'Atelier."},
		"en": {"Webhook test", "This is a test notification from the Atelier intranet."},
	},
}
