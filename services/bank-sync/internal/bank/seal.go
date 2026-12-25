package bank

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// keySubject is the keyring subject of the texts of an account.
func keySubject(accountID string) string { return "bank-account:" + accountID }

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

// eventTexts seals the texts of t for finance, which shares the KEK but not the data keys, as
// "<KEK ID>:<base64>": the KEK may change before the event is read.
func (s *Service) eventTexts(t Transaction) (string, error) {
	raw, err := json.Marshal(map[string]string{"counterparty": t.Counterparty, "remittance": t.Remittance})
	if err != nil {
		return "", err
	}
	sealed, err := s.KEK.Wrap(raw)
	return s.KEK.ID() + ":" + base64.StdEncoding.EncodeToString(sealed), err
}

// SealStored seals the texts of the transactions stored in clear by older versions.
func (s *Service) SealStored(ctx context.Context) (int, error) {
	inClear := bson.D{{Key: "$regex", Value: cryptox.ClearPattern}, {Key: "$options", Value: "s"}}
	filter := bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "counterparty", Value: inClear}}, bson.D{{Key: "remittance", Value: inClear}}}}}
	for n := 0; ; {
		txs, err := mongox.Find[Transaction](ctx, s.Store.Transactions, filter, options.Find().SetLimit(batch))
		if err != nil || len(txs) == 0 {
			return n, err
		}
		for _, t := range txs {
			if t, err = s.openTexts(ctx, t); err != nil {
				return n, err
			}
			if t, err = s.sealTexts(ctx, t); err != nil {
				return n, err
			}
			if _, err := s.Store.Transactions.UpdateOne(ctx, mongox.ByID(t.ID), bson.D{{Key: "$set", Value: bson.D{
				{Key: "counterparty", Value: t.Counterparty}, {Key: "remittance", Value: t.Remittance}}}}); err != nil {
				return n, err
			}
			n++
		}
	}
}
