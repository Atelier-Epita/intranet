// Package store holds the finance MongoDB collections, indexes, transactions and helpers.
//
// Finance documents are plain versioned documents (no event sourcing): every write runs in a
// MongoDB transaction that also enqueues the domain events and audit records in the outbox, so
// that numbering, journal entries and state changes commit or roll back together.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Store gives access to the finance database.
type Store struct {
	*docstore.Store

	Customers    *mongo.Collection
	Suppliers    *mongo.Collection
	Quotes       *mongo.Collection
	Invoices     *mongo.Collection
	Payments     *mongo.Collection
	Transactions *mongo.Collection
	Categories   *mongo.Collection
	Purchases    *mongo.Collection
	Expenses     *mongo.Collection
	Budgets      *mongo.Collection
	Journal      *mongo.Collection
	Counters     *mongo.Collection
	Settings     *mongo.Collection
	// Received are the supplier invoices of the approved platform, PlatformMessages what is sent to it and
	// PlatformState the position in its flows.
	Received         *mongo.Collection
	PlatformMessages *mongo.Collection
	PlatformState    *mongo.Collection
	// Templates are the versions of the quote template, TemplateArchives their files.
	Templates        *mongo.Collection
	TemplateArchives *mongo.Collection

	// Index hashes the search terms of documents (blind index).
	Index *blindindex.Index
}

// New returns a store on db, searching documents with index.
func New(client *mongo.Client, db *mongo.Database, index *blindindex.Index) *Store {
	c := db.Collection
	return &Store{
		Store: docstore.New(client, db, "finance"), Index: index,
		Customers: c("customers"), Suppliers: c("suppliers"), Quotes: c("quotes"), Invoices: c("invoices"),
		Payments: c("payments"), Transactions: c("bank_transactions"), Categories: c("categories"), Purchases: c("purchases"),
		Expenses: c("expenses"), Budgets: c("budgets"), Journal: c("journal_entries"),
		Counters: c("counters"), Settings: c("settings"),
		Received: c("received_invoices"), PlatformMessages: c("platform_messages"), PlatformState: c("platform_state"),
		Templates: c("quote_templates"), TemplateArchives: c("quote_template_archives"),
	}
}

// unique returns a unique index on keys, partial on the existence of the first key.
func unique(keys ...string) mongo.IndexModel {
	m := mongox.Index(keys...)
	m.Options = options.Index().SetUnique(true).SetPartialFilterExpression(
		bson.D{{Key: keys[0], Value: bson.D{{Key: "$type", Value: "string"}}}})
	return m
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx := mongox.Index
	scoped := func(extra ...mongo.IndexModel) []mongo.IndexModel {
		return append([]mongo.IndexModel{
			idx("deleted_at", "_id"), idx("site_id", "_id"), idx("project_id", "_id"), idx("status", "_id"),
		}, extra...)
	}
	return mongox.Indexes{
		s.Customers: {idx("deleted_at", "_id"), idx("search_terms", "_id"), idx("user_id", "_id")},
		s.Suppliers: {idx("deleted_at", "_id"), idx("search_terms", "_id")},
		s.Quotes:    scoped(idx("customer_id", "_id"), idx("order_id", "_id"), idx("status", "valid_until"), idx("search_terms", "_id")),
		s.Invoices: scoped(idx("customer_id", "_id"), idx("order_id", "_id"), unique("number"), idx("credited_invoice_id"),
			idx("site_id", "status", "gross_cents"), idx("pdf.state", "pdf.next_attempt_at"),
			idx("status", "due_date", "_id"), idx("site_id", "status", "due_date"), idx("due_date", "_id"), idx("search_terms", "_id")),
		s.Payments: {idx("site_id", "_id"), idx("allocations.id", "_id"), unique("bank_transaction_id")},
		s.Transactions: {idx("site_id", "status", "_id"), idx("status", "_id"),
			idx("site_id", "counterparty_key", "status"),
			idx("status", "suggestions.0.id")},
		s.Purchases:        scoped(idx("requested_by", "_id"), idx("budget_id"), idx("supplier_id", "_id"), idx("search_terms", "_id")),
		s.Expenses:         scoped(idx("requester_id", "_id"), idx("budget_id")),
		s.Budgets:          {idx("deleted_at", "_id"), idx("site_id", "_id"), idx("project_id", "_id")},
		s.Received:         {unique("flow_id"), idx("status", "_id"), idx("invoice.number", "invoice.seller.siren"), idx("search_terms", "_id")},
		s.PlatformMessages: {idx("state", "next_attempt_at", "_id"), idx("invoice_id")},
		s.Templates:        {mongox.Unique("number"), idx("activated_at", "_id")},
		s.Journal:          {idx("site_id", "fiscal_year", "_id"), idx("source.id")},
	}.Ensure(ctx)
}
