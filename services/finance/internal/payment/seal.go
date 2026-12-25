package payment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

const (
	// hashedPrefix starts the counterparty keys that are keyed hashes; older ones are names.
	hashedPrefix = "h1:"
	sealBatch    = 200
)

// keySubject is the keyring subject of the texts of a bank account.
func keySubject(accountID string) string { return "bank-account:" + accountID }

// counterpartyKey identifies a counterparty by a keyed hash of its name.
func counterpartyKey(st *store.Store, name string) string {
	terms := st.Index.Terms(name)
	if len(terms) == 0 {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.Join(terms, ",")))
	return hashedPrefix + hex.EncodeToString(sum[:16])
}

// texts returns the sealed texts of t by keyring field, which names t: they cannot be swapped with those of
// another transaction.
func texts(t *Transaction) map[string]*string {
	return map[string]*string{t.ID + "/counterparty": &t.Counterparty, t.ID + "/remittance": &t.Remittance}
}

// sealTexts returns t with its counterparty and remittance sealed for storage.
func (s *Service) sealTexts(ctx context.Context, t Transaction) (Transaction, error) {
	for name, p := range texts(&t) {
		v, err := s.Keys.SealField(ctx, keySubject(t.AccountID), name, *p)
		if err != nil {
			return t, err
		}
		*p = v
	}
	return t, nil
}

// openTexts returns t with its texts in clear.
func (s *Service) openTexts(ctx context.Context, t Transaction) (Transaction, error) {
	for name, p := range texts(&t) {
		if !cryptox.Sealed(*p) {
			continue
		}
		v, err := s.Keys.OpenField(ctx, keySubject(t.AccountID), name, *p)
		if err != nil {
			return t, err
		}
		*p = v
	}
	return t, nil
}

// openAll opens the texts of txs in place.
func (s *Service) openAll(ctx context.Context, txs []Transaction) error {
	for i, t := range txs {
		o, err := s.openTexts(ctx, t)
		if err != nil {
			return store.Problem(err, "")
		}
		txs[i] = o
	}
	return nil
}

// SealStored seals the texts of the transactions stored in clear by older versions, and hashes
// their counterparty keys.
func (s *Service) SealStored(ctx context.Context) (int, error) {
	matches := func(pattern string) bson.D {
		return bson.D{{Key: "$regex", Value: pattern}, {Key: "$options", Value: "s"}}
	}
	filter := bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "counterparty", Value: matches(cryptox.ClearPattern)}}, bson.D{{Key: "remittance", Value: matches(cryptox.ClearPattern)}},
		bson.D{{Key: "counterparty_key", Value: matches("^(?!" + hashedPrefix + ").")}}}}}
	for n := 0; ; {
		txs, err := mongox.Find[Transaction](ctx, s.Store.Transactions, filter, options.Find().SetLimit(sealBatch))
		if err != nil || len(txs) == 0 {
			return n, err
		}
		for _, t := range txs {
			if t, err = s.openTexts(ctx, t); err != nil {
				return n, err
			}
			key := counterpartyKey(s.Store, t.Counterparty)
			if t, err = s.sealTexts(ctx, t); err != nil {
				return n, err
			}
			if _, err := s.Store.Transactions.UpdateOne(ctx, mongox.ByID(t.ID), bson.D{{Key: "$set", Value: bson.D{
				{Key: "counterparty", Value: t.Counterparty}, {Key: "remittance", Value: t.Remittance},
				{Key: "counterparty_key", Value: key}}}}); err != nil {
				return n, err
			}
			n++
		}
	}
}
