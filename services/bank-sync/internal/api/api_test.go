package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func TestConnections(t *testing.T) {
	x := newHarness(t)
	body := map[string]any{"site_id": "paris", "provider": "mock", "name": "Banque", "token": ""}
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", "", body), http.StatusUnauthorized, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer, body), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer, map[string]any{"name": 1}), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer, map[string]any{"name": "x"}), http.StatusUnprocessableEntity, nil)
	x.authz.Grant(treasurer, PermManage, paris)
	x.authz.Grant(treasurer, PermRead, paris)
	x.authz.Grant(reader, PermRead, paris)
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer, map[string]any{"site_id": "paris", "provider": "x", "name": "x"}),
		http.StatusUnprocessableEntity, nil)
	var c bank.Connection
	w := x.Call(http.MethodPost, "/v1/bank/connections", treasurer, body)
	x.Expect(w, http.StatusCreated, &c)
	if c.Status != bank.StatusActive || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("created %s", w.Body)
	}
	if checks := x.authz.Checks(); checks[len(checks)-1] != PermManage+" atl:settings:paris:site/paris" {
		t.Fatalf("checks %v", checks)
	}
	path := "/v1/bank/connections/" + c.ID
	x.Expect(x.Call(http.MethodGet, path, reader, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, path, stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/connections/nope", reader, nil), http.StatusNotFound, nil)
	var list listPage[bank.Connection]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/connections?site=paris&status=active", reader, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("list %+v", list)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/bank/connections", stranger, nil), http.StatusOK, &list)
	if len(list.Items) != 0 {
		t.Fatal("stranger sees connections")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/bank/connections?site=paris", stranger, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/connections?limit=0", reader, nil), http.StatusBadRequest, nil)
	if len(x.env.Audits(t, "bank.connection.read")) != 1 || len(x.env.Audits(t, "bank.connection.list")) != 2 {
		t.Fatal("read audits")
	}
	var res bank.SyncResult
	x.Expect(x.Call(http.MethodPost, path+"/sync", reader, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path+"/sync", treasurer, nil), http.StatusOK, &res)
	if res.Accounts != 2 || res.Imported == 0 {
		t.Fatalf("sync %+v", res)
	}
	x.Expect(x.Call(http.MethodGet, path+"/callback?code=x&state=y", treasurer, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodDelete, path, reader, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodDelete, path, treasurer, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodDelete, path, treasurer, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodPost, path+"/sync", treasurer, nil), http.StatusNotFound, nil)
}

func TestCallback(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(treasurer, PermManage, paris)
	var c bank.Connection
	x.Expect(x.Call(http.MethodPost, "/v1/bank/connections", treasurer, map[string]any{"site_id": "paris", "provider": testenv.FakeName,
		"name": "LCL", "institution": map[string]string{"name": "LCL", "country": "FR"}}), http.StatusCreated, &c)
	if c.Status != bank.StatusPending || c.AuthURL == "" {
		t.Fatalf("pending %+v", c)
	}
	state := url.QueryEscape(x.env.Fake.LastStart.State)
	path := "/v1/bank/connections/" + c.ID + "/callback"
	x.Expect(x.Call(http.MethodGet, path+"?error=access_denied&state="+state, treasurer, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, path+"?code=ok&state=bad", treasurer, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, path+"?code=ok&state="+state, reader, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, path+"?code=ok&state="+state, treasurer, nil), http.StatusOK, &c)
	if c.Status != bank.StatusActive {
		t.Fatalf("active %+v", c)
	}
}

func TestAccountsAndTransactions(t *testing.T) {
	x := newHarness(t)
	conn := x.env.Connect(t, "paris")
	if _, err := x.env.Bank.Sync(testenv.Service(), conn); err != nil {
		t.Fatal(err)
	}
	x.authz.Grant(reader, PermRead, paris)
	var accs listPage[bank.Account]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts?site=paris&limit=1", reader, nil), http.StatusOK, &accs)
	if len(accs.Items) != 1 || accs.NextCursor == "" || !strings.HasPrefix(accs.Items[0].IBANMasked, "••••") {
		t.Fatalf("accounts %+v", accs)
	}
	var second listPage[bank.Account]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts?cursor="+accs.NextCursor, reader, nil), http.StatusOK, &second)
	if len(second.Items) != 1 || second.NextCursor != "" {
		t.Fatalf("second page %+v", second)
	}
	id := accs.Items[0].ID
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts/"+id, reader, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts/"+id, stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts/nope", reader, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts?cursor=!!", reader, nil), http.StatusBadRequest, nil)
	var txs listPage[bank.Transaction]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions?limit=3&account="+id, reader, nil), http.StatusOK, &txs)
	if len(txs.Items) != 3 || txs.NextCursor == "" {
		t.Fatalf("transactions %+v", txs)
	}
	last := txs.Items[2]
	var next listPage[bank.Transaction]
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions?limit=3&account="+id+"&cursor="+txs.NextCursor, reader, nil), http.StatusOK, &next)
	if len(next.Items) == 0 || next.Items[0].BookingDate > last.BookingDate || next.Items[0].ID == last.ID {
		t.Fatalf("next page %+v", next.Items)
	}
	txs = listPage[bank.Transaction]{}
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions?direction=up", reader, nil), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions?limit=x", reader, nil), http.StatusBadRequest, nil)
	bad := "eyJpIjoieCIsImsiOiJ4In0" // {"i":"x","k":"x"}
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions?cursor="+bad, reader, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions?site=lyon", reader, nil), http.StatusOK, &txs)
	if len(txs.Items) != 0 {
		t.Fatal("other site")
	}
	if len(x.env.Audits(t, "bank.account.read")) != 1 || len(x.env.Audits(t, "bank.transaction.list")) != 3 ||
		len(x.env.Audits(t, "bank.account.list")) != 2 {
		t.Fatal("audits")
	}
	x.authz.err = problem.Forbidden("a recent passkey validation is required").WithCode("step_up_required")
	w := x.Call(http.MethodGet, "/v1/bank/accounts/"+id, reader, nil)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "step_up_required") {
		t.Fatalf("step-up hidden: %d %s", w.Code, w.Body)
	}
	x.authz.err = nil
	x.authz.Fail = true
	x.Expect(x.Call(http.MethodGet, "/v1/bank/transactions", reader, nil), http.StatusServiceUnavailable, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts", reader, nil), http.StatusServiceUnavailable, nil)
}

// TestListAuditHoldsNoFreeText: any member may call the lists, so their filters must not reach the audit log.
func TestListAuditHoldsNoFreeText(t *testing.T) {
	x := newHarness(t)
	const text = "forged%20entry"
	id := "01M4B54TZCHB99WWN4Z6EG29Y4"
	for _, q := range []string{"accounts?connection=" + text, "accounts?connection=" + id, "transactions?account=" + text,
		"connections?status=" + text} {
		x.Expect(x.Call(http.MethodGet, "/v1/bank/"+q, stranger, nil), http.StatusOK, nil)
	}
	x.authz.Grant(reader, PermRead, all)
	x.Expect(x.Call(http.MethodGet, "/v1/bank/accounts?site="+text, reader, nil), http.StatusOK, nil)
	recs := slices.Concat(x.env.Audits(t, "bank.account.list"), x.env.Audits(t, "bank.transaction.list"), x.env.Audits(t, "bank.connection.list"))
	if len(recs) != 5 {
		t.Fatalf("%d records", len(recs))
	}
	raw, err := json.Marshal(recs)
	if err != nil || strings.Contains(string(raw), "forged") || !strings.Contains(string(raw), id) {
		t.Fatalf("audit %s %v", raw, err)
	}
}

func TestStoreDown(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(reader, PermRead, all)
	_ = x.env.Store.Client.Disconnect(t.Context())
	for _, p := range []string{"/v1/bank/connections", "/v1/bank/accounts", "/v1/bank/transactions",
		"/v1/bank/accounts/01M4B54TZCHB99WWN4Z6EG29Y4", "/v1/bank/connections/01M4B54TZCHB99WWN4Z6EG29Y4"} {
		x.Expect(x.Call(http.MethodGet, p, reader, nil), http.StatusServiceUnavailable, nil)
	}
}
