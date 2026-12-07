package enablebanking

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

var now = time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)

// fake serves the documented Enable Banking endpoints and checks the application JWT.
type fake struct {
	t       *testing.T
	key     *rsa.PublicKey
	status  string
	pages   int
	deleted bool
	auth    map[string]any
}

func (f *fake) verify(r *http.Request) bool {
	jwt, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	parts := strings.Split(jwt, ".")
	if !ok || len(parts) != 3 {
		return false
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(f.key, crypto.SHA256, sum[:], sig) != nil {
		return false
	}
	var h, c map[string]any
	hb, _ := base64.RawURLEncoding.DecodeString(parts[0])
	cb, _ := base64.RawURLEncoding.DecodeString(parts[1])
	_ = json.Unmarshal(hb, &h)
	_ = json.Unmarshal(cb, &c)
	return h["kid"] == "app-1" && h["alg"] == "RS256" && c["iss"] == "enablebanking.com" &&
		c["aud"] == "api.enablebanking.com" && c["exp"].(float64)-c["iat"].(float64) == 3600
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !f.verify(r) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	write := func(s string) { _, _ = w.Write([]byte(s)) }
	switch r.Method + " " + r.URL.Path {
	case "POST /auth":
		_ = json.NewDecoder(r.Body).Decode(&f.auth)
		write(`{"url":"https://bank.example/authorize?x=1","authorization_id":"a1"}`)
	case "POST /sessions":
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["code"] != "good" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		write(`{"session_id":"s1","accounts":[{"uid":"acc-1"}],"access":{"valid_until":"2027-01-05T10:00:00Z"}}`)
	case "GET /sessions/s1":
		write(`{"status":"` + f.status + `","accounts":["acc-1",{"uid":"acc-2"}]}`)
	case "DELETE /sessions/s1":
		f.deleted = true
	case "GET /accounts/acc-1/details", "GET /accounts/acc-2/details":
		write(`{"name":"Compte LCL","currency":"EUR","account_id":{"iban":"FR7630002005500000157845Z02"}}`)
	case "GET /accounts/acc-1/balances":
		write(`{"balances":[{"balance_amount":{"amount":"10.00","currency":"EUR"},"balance_type":"ITAV"},
			{"balance_amount":{"amount":"1500.10","currency":"EUR"},"balance_type":"CLBD","reference_date":"2026-10-06"},
			{"balance_amount":{"amount":"1.00","currency":"EUR"},"balance_type":"OTHER"}]}`)
	case "GET /accounts/acc-2/balances":
		write(`{"balances":[]}`)
	case "GET /accounts/acc-1/transactions":
		f.transactions(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fake) transactions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("date_from") != "2026-09-01" || q.Get("date_to") != "2026-10-07" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.pages++
	if q.Get("continuation_key") == "" {
		_, _ = w.Write([]byte(`{"continuation_key":"k2","transactions":[
			{"entry_reference":"E1","transaction_amount":{"amount":"42.50","currency":"EUR"},"credit_debit_indicator":"CRDT",
			 "status":"BOOK","booking_date":"2026-09-02","value_date":"2026-09-03","debtor":{"name":" Client SA "},
			 "remittance_information":["F-PARIS-2026-0004","merci"],"bank_transaction_code":{"description":"Virement","code":"RCDT"}},
			{"entry_reference":"P1","transaction_amount":{"amount":"1","currency":"EUR"},"status":"PDNG","booking_date":"2026-09-02"}]}`))
		return
	}
	_, _ = w.Write([]byte(`{"continuation_key":"","transactions":[
		{"transaction_id":"T2","transaction_amount":{"amount":"12","currency":"EUR"},"credit_debit_indicator":"DBIT",
		 "booking_date":"2026-09-05","creditor":{"name":"Fournisseur"}},
		{"transaction_amount":{"amount":"3.10","currency":"EUR"},"credit_debit_indicator":"DBIT","transaction_date":"2026-09-06"}]}`))
}

func setup(t *testing.T) (*EnableBanking, *fake) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fake{t: t, key: &key.PublicKey, status: "AUTHORIZED"}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := provider.NewClient(Name, time.Second)
	c.Retries = 0
	e := New(srv.URL, "app-1", key, "business", c)
	e.Now = func() time.Time { return now }
	return e, f
}

func TestFlow(t *testing.T) {
	e, f := setup(t)
	ctx := context.Background()
	if e.Name() != Name {
		t.Fatal("name")
	}
	if _, err := e.Start(ctx, provider.Start{}); !errors.Is(err, provider.ErrInput) {
		t.Fatal("start input")
	}
	st, err := e.Start(ctx, provider.Start{State: "st", RedirectURL: "https://intranet/cb",
		Institution: provider.Institution{Name: "LCL", Country: "FR"}, ValidUntil: now.AddDate(0, 0, 90)})
	if err != nil || st.AuthURL != "https://bank.example/authorize?x=1" || st.Session != nil {
		t.Fatalf("start %+v %v", st, err)
	}
	if f.auth["state"] != "st" || f.auth["psu_type"] != "business" || f.auth["access"].(map[string]any)["valid_until"] != "2027-01-05T10:00:00Z" {
		t.Fatalf("auth body %v", f.auth)
	}
	if _, err := e.Complete(ctx, ""); !errors.Is(err, provider.ErrInput) {
		t.Fatal("empty code")
	}
	if _, err := e.Complete(ctx, "bad"); !errors.Is(err, provider.ErrConsent) {
		t.Fatalf("bad code: %v", err)
	}
	s, err := e.Complete(ctx, "good")
	if err != nil || s.Secret != "s1" || s.ExpiresAt == nil || s.ExpiresAt.Format(time.DateOnly) != "2027-01-05" {
		t.Fatalf("session %+v %v", s, err)
	}
	accs, err := e.Accounts(ctx, s)
	if err != nil || len(accs) != 2 {
		t.Fatalf("accounts %v %v", accs, err)
	}
	if a := accs[0]; a.Ref != "acc-1" || a.IBAN != "FR7630002005500000157845Z02" || a.Balance.AmountCents != 150010 ||
		a.Balance.Type != "CLBD" || a.Balance.At.Format(time.DateOnly) != "2026-10-06" {
		t.Fatalf("account %+v %+v", a, a.Balance)
	}
	if accs[1].Balance != nil {
		t.Fatal("no balance expected")
	}
	if e.Revoke(ctx, s) != nil || !f.deleted {
		t.Fatal("revoke")
	}
	f.status = "EXPIRED"
	if _, err := e.Accounts(ctx, s); !errors.Is(err, provider.ErrConsent) {
		t.Fatal("expired session")
	}
	if _, err := e.Accounts(ctx, provider.Session{Secret: "gone"}); !errors.Is(err, provider.ErrConsent) {
		t.Fatal("unknown session")
	}
}

func TestTransactions(t *testing.T) {
	e, f := setup(t)
	ctx := context.Background()
	from, to := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), now
	txs, err := e.Transactions(ctx, provider.Session{}, "acc-1", from, to)
	if err != nil || len(txs) != 3 || f.pages != 2 {
		t.Fatalf("transactions %v %v %d", txs, err, f.pages)
	}
	in, out, hashed := txs[0], txs[1], txs[2]
	if in.ID != "E1" || in.AmountCents != 4250 || in.Counterparty != "Client SA" || in.Remittance != "F-PARIS-2026-0004 merci" ||
		in.ValueDate == nil || in.Category != "Virement RCDT" {
		t.Fatalf("credit %+v", in)
	}
	if out.ID != "T2" || out.AmountCents != -1200 || out.Counterparty != "Fournisseur" {
		t.Fatalf("debit %+v", out)
	}
	if !strings.HasPrefix(hashed.ID, "h:") || hashed.BookingDate.Format(time.DateOnly) != "2026-09-06" {
		t.Fatalf("hashed %+v", hashed)
	}
	if _, err := e.Transactions(ctx, provider.Session{}, "acc-2", from, to); !errors.Is(err, provider.ErrConsent) {
		t.Fatalf("unknown account: %v", err)
	}
	if _, err := (transaction{Amount: amount{Amount: "x"}}).convert(); err == nil {
		t.Fatal("bad amount")
	}
	if _, err := (transaction{Amount: amount{Amount: "1"}}).convert(); err == nil {
		t.Fatal("no date")
	}
	var u uid
	if u.UnmarshalJSON([]byte(`1`)) == nil {
		t.Fatal("bad uid")
	}
}

func TestCredentials(t *testing.T) {
	e, _ := setup(t)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	e.Key = other
	if _, err := e.Accounts(context.Background(), provider.Session{Secret: "s1"}); !errors.Is(err, provider.ErrCredentials) {
		t.Fatalf("wrong key: %v", err)
	}
}

// serveRoutes points e at a server answering 200 with routes["METHOD /path"] and 500 otherwise.
func serveRoutes(t *testing.T, e *EnableBanking, routes map[string]string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	e.BaseURL = srv.URL
}

func TestUnusableKey(t *testing.T) {
	e, _ := setup(t)
	e.Key = &rsa.PrivateKey{}
	in := provider.Start{State: "st", RedirectURL: "https://intranet/cb", Institution: provider.Institution{Name: "LCL", Country: "FR"}}
	if _, err := e.Start(context.Background(), in); err == nil || errors.Is(err, provider.ErrCredentials) {
		t.Fatalf("unsignable token: %v", err)
	}
}

func TestIncompleteAnswers(t *testing.T) {
	e, _ := setup(t)
	ctx := context.Background()
	in := provider.Start{State: "st", RedirectURL: "https://intranet/cb", Institution: provider.Institution{Name: "LCL", Country: "FR"}}
	serveRoutes(t, e, map[string]string{"POST /auth": `{}`, "POST /sessions": `{}`})
	if _, err := e.Start(ctx, in); err == nil || !strings.Contains(err.Error(), "authorisation URL") {
		t.Fatalf("no url: %v", err)
	}
	if _, err := e.Complete(ctx, "good"); err == nil || !strings.Contains(err.Error(), "session ID") {
		t.Fatalf("no session: %v", err)
	}
	serveRoutes(t, e, nil)
	if _, err := e.Start(ctx, in); provider.HTTPStatus(err) != http.StatusInternalServerError {
		t.Fatalf("start failure: %v", err)
	}
}

func TestAccountFailures(t *testing.T) {
	e, _ := setup(t)
	ctx := context.Background()
	s := provider.Session{Secret: "s1"}
	session := `{"accounts":["acc-1"]}`
	details := `{"name":"Compte","currency":"EUR"}`
	for name, routes := range map[string]map[string]string{
		"details":  {"GET /sessions/s1": session},
		"balances": {"GET /sessions/s1": session, "GET /accounts/acc-1/details": details},
		"amount": {"GET /sessions/s1": session, "GET /accounts/acc-1/details": details,
			"GET /accounts/acc-1/balances": `{"balances":[{"balance_amount":{"amount":"x","currency":"EUR"},"balance_type":"CLBD"}]}`},
	} {
		serveRoutes(t, e, routes)
		if _, err := e.Accounts(ctx, s); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestTransactionFailures(t *testing.T) {
	e, _ := setup(t)
	ctx := context.Background()
	from := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	serveRoutes(t, e, map[string]string{"GET /accounts/acc-1/transactions": `{"transactions":[
		{"transaction_amount":{"amount":"x","currency":"EUR"},"status":"BOOK","booking_date":"2026-09-02"}]}`})
	if _, err := e.Transactions(ctx, provider.Session{}, "acc-1", from, now); err == nil {
		t.Fatal("bad booked transaction")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"continuation_key":"` + r.URL.Query().Get("continuation_key") + `x","transactions":[]}`))
	}))
	t.Cleanup(srv.Close)
	e.BaseURL = srv.URL
	if _, err := e.Transactions(ctx, provider.Session{}, "acc-1", from, now); err == nil || !strings.Contains(err.Error(), "transaction pages") {
		t.Fatalf("endless continuation: %v", err)
	}
	neg, err := (transaction{Amount: amount{Amount: "-5.00"}, Indicator: "CRDT", BookingDate: "2026-09-02"}).convert()
	if err != nil || neg.AmountCents != 500 {
		t.Fatalf("negative credit: %+v %v", neg, err)
	}
}
