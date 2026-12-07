package wise

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

const ott = "one-time-token"

// fake serves the documented Wise endpoints for token "good"; statements require SCA when sca is set.
type fake struct {
	key        *rsa.PublicKey
	sca        bool
	statements int
	badDate    bool
	balances   string
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer good" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch {
	case r.URL.Path == "/v2/profiles":
		_, _ = w.Write([]byte(`[{"id":11,"type":"BUSINESS"}]`))
	case r.URL.Path == "/v4/profiles/11/balances":
		if r.URL.Query().Get("types") != "STANDARD" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch f.balances {
		case "fail":
			w.WriteHeader(http.StatusInternalServerError)
		case "badAmount":
			_, _ = w.Write([]byte(`[{"id":21,"currency":"EUR","amount":{"value":1.234,"currency":"EUR"}}]`))
		default:
			_, _ = w.Write([]byte(`[{"id":21,"currency":"EUR","amount":{"value":1234.5,"currency":"EUR"}},
			{"id":22,"currency":"GBP","name":"Pounds","amount":{"value":-3,"currency":"GBP"}}]`))
		}
	case strings.HasPrefix(r.URL.Path, "/v1/profiles/11/balance-statements/21/statement.json"):
		f.statement(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fake) statement(w http.ResponseWriter, r *http.Request) {
	if f.sca {
		sig, _ := base64.StdEncoding.DecodeString(r.Header.Get("X-Signature"))
		sum := sha256.Sum256([]byte(ott))
		if r.Header.Get("X-2fa-Approval") != ott || rsa.VerifyPKCS1v15(f.key, crypto.SHA256, sum[:], sig) != nil {
			w.Header().Set("X-2fa-Approval-Result", "REJECTED")
			w.Header().Set("X-2fa-Approval", ott)
			w.WriteHeader(http.StatusForbidden)
			return
		}
	}
	q := r.URL.Query()
	start, err1 := time.Parse(time.RFC3339Nano, q.Get("intervalStart"))
	end, err2 := time.Parse(time.RFC3339Nano, q.Get("intervalEnd"))
	if err1 != nil || err2 != nil || q.Get("currency") != "EUR" || end.Sub(start) > 469*24*time.Hour {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.statements++
	date := start.Add(time.Hour).Format(time.RFC3339Nano)
	if f.badDate {
		date = "yesterday"
	}
	_, _ = fmt.Fprintf(w, `{"transactions":[
		{"type":"CREDIT","date":%q,"amount":{"value":100.25,"currency":"EUR"},"referenceNumber":"TRANSFER-%d",
		 "details":{"type":"DEPOSIT","description":"Received money","senderName":"ACME","paymentReference":"F-PARIS-2026-0001"}},
		{"type":"DEBIT","date":%q,"amount":{"value":-9.99,"currency":"EUR"},"referenceNumber":"CARD-%d",
		 "details":{"type":"CARD","description":"Card payment","merchant":{"name":"Shop"}}}]}`, date, f.statements, date, f.statements)
}

func setup(t *testing.T, sca bool, key *rsa.PrivateKey) (*Wise, *fake) {
	t.Helper()
	f := &fake{sca: sca}
	if key != nil {
		f.key = &key.PublicKey
	}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := provider.NewClient(Name, time.Second)
	c.Retries = 0
	return New(srv.URL+"/", c, key), f
}

func TestStartAndAccounts(t *testing.T) {
	w, _ := setup(t, false, nil)
	ctx := context.Background()
	if w.Name() != Name {
		t.Fatal("name")
	}
	if _, err := w.Start(ctx, provider.Start{}); !errors.Is(err, provider.ErrInput) {
		t.Fatalf("empty token: %v", err)
	}
	if _, err := w.Start(ctx, provider.Start{Token: "bad"}); !errors.Is(err, provider.ErrCredentials) {
		t.Fatalf("bad token: %v", err)
	}
	st, err := w.Start(ctx, provider.Start{Token: " good "})
	if err != nil || st.Session == nil || st.Session.Secret != "good" || st.Session.ExpiresAt != nil || st.AuthURL != "" {
		t.Fatalf("start %+v %v", st, err)
	}
	accs, err := w.Accounts(ctx, *st.Session)
	if err != nil || len(accs) != 2 {
		t.Fatalf("accounts %v %v", accs, err)
	}
	if a := accs[0]; a.Ref != "11/21/EUR" || a.Name != "Wise business EUR" || a.Balance.AmountCents != 123450 {
		t.Fatalf("eur %+v", a)
	}
	if a := accs[1]; a.Name != "Pounds" || a.Balance.AmountCents != -300 {
		t.Fatalf("gbp %+v", a)
	}
	if _, err := w.Accounts(ctx, provider.Session{Secret: "bad"}); !errors.Is(err, provider.ErrCredentials) {
		t.Fatal("accounts with bad token")
	}
	if _, err := w.Complete(ctx, "x"); !errors.Is(err, provider.ErrUnsupported) || w.Revoke(ctx, *st.Session) != nil {
		t.Fatal("complete / revoke")
	}
}

func TestAccountsFailures(t *testing.T) {
	w, f := setup(t, false, nil)
	s := provider.Session{Secret: "good"}
	f.balances = "fail"
	if _, err := w.Accounts(context.Background(), s); provider.HTTPStatus(err) != http.StatusInternalServerError {
		t.Fatalf("balances failure: %v", err)
	}
	f.balances = "badAmount"
	if _, err := w.Accounts(context.Background(), s); err == nil {
		t.Fatal("bad balance amount")
	}
}

func TestTransactions(t *testing.T) {
	w, f := setup(t, false, nil)
	ctx := context.Background()
	s := provider.Session{Secret: "good"}
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	txs, err := w.Transactions(ctx, s, "11/21/EUR", from, from.AddDate(1, 0, 0))
	if err != nil || f.statements != 3 || len(txs) != 6 {
		t.Fatalf("windows %d %d %v", f.statements, len(txs), err)
	}
	in, out := txs[0], txs[1]
	if in.ID != "TRANSFER-1" || in.AmountCents != 10025 || in.Counterparty != "ACME" || in.Remittance != "F-PARIS-2026-0001" ||
		!in.BookingDate.Equal(from) || in.Category != "DEPOSIT" {
		t.Fatalf("credit %+v", in)
	}
	if out.AmountCents != -999 || out.Counterparty != "Shop" || out.Remittance != "Card payment" {
		t.Fatalf("debit %+v", out)
	}
	for _, ref := range []string{"11/21", "x/21/EUR", "11/y/EUR"} {
		if _, err := w.Transactions(ctx, s, ref, from, from); !errors.Is(err, provider.ErrInput) {
			t.Fatalf("ref %q: %v", ref, err)
		}
	}
	if _, err := w.Transactions(ctx, s, "11/99/EUR", from, from); !errors.Is(err, provider.ErrConsent) && provider.HTTPStatus(err) != 404 {
		t.Fatalf("unknown balance: %v", err)
	}
	f.badDate = true
	if _, err := w.Transactions(ctx, s, "11/21/EUR", from, from); err == nil {
		t.Fatal("bad date")
	}
}

func TestSCA(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	s := provider.Session{Secret: "good"}
	day := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	w, _ := setup(t, true, key)
	if txs, err := w.Transactions(ctx, s, "11/21/EUR", day, day); err != nil || len(txs) != 2 {
		t.Fatalf("signed: %v", err)
	}
	unsigned, _ := setup(t, true, nil)
	if _, err := unsigned.Transactions(ctx, s, "11/21/EUR", day, day); !errors.Is(err, ErrSCA) {
		t.Fatalf("without key: %v", err)
	}
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	wrong, f := setup(t, true, other)
	f.key = &key.PublicKey
	if _, err := wrong.Transactions(ctx, s, "11/21/EUR", day, day); !errors.Is(err, provider.ErrConsent) {
		t.Fatalf("wrong key: %v", err)
	}
	if err := w.approve(ctx, provider.Request{}, errors.New("plain"), nil); err == nil || err.Error() != "plain" {
		t.Fatal("non status error")
	}
	broken, _ := setup(t, true, &rsa.PrivateKey{})
	if _, err := broken.Transactions(ctx, s, "11/21/EUR", day, day); err == nil || provider.HTTPStatus(err) != 0 {
		t.Fatalf("unsignable challenge: %v", err)
	}
	challenge := &provider.StatusError{Provider: Name, Status: http.StatusForbidden,
		Header: http.Header{"X-2fa-Approval-Result": {"REJECTED"}, "X-2fa-Approval": {ott}}}
	replay := provider.Request{Method: http.MethodGet, URL: w.BaseURL + "/v2/profiles"}
	if err := w.approve(ctx, replay, challenge, nil); provider.HTTPStatus(err) != http.StatusUnauthorized {
		t.Fatalf("replay without headers: %v", err)
	}
}

func TestConvert(t *testing.T) {
	if _, err := convert("", "2026-01-01T00:00:00Z", money{Value: "1", Currency: "EUR"}, ""); err == nil {
		t.Fatal("missing reference")
	}
	if _, err := convert("R", "2026-01-01T00:00:00Z", money{Value: "1.234", Currency: "EUR"}, ""); err == nil {
		t.Fatal("bad amount")
	}
	if first(" ", "", "x") != "x" || first() != "" {
		t.Fatal("first")
	}
}
