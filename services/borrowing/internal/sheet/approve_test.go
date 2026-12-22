package sheet_test

import (
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// pending creates a signed sheet awaiting approval.
func pending(t *testing.T, e *testenv.Env, in sheet.Input) sheet.Sheet {
	t.Helper()
	sh, err := e.Sheets.Create(testkit.As(testenv.Admin), in)
	if err != nil {
		t.Fatal(err)
	}
	return e.Sign(t, sh)
}

// TestConcurrentApprovals approves sheets sharing an item at the same time: only one gets it.
func TestConcurrentApprovals(t *testing.T) {
	const n = 6
	e := testenv.New(t)
	shared := e.Item(testenv.Site).ID
	sheets := make([]sheet.Sheet, n)
	for i := range sheets {
		sheets[i] = pending(t, e, e.MemberInput(e.Item(testenv.Site).ID, shared))
	}
	// Hold every approval at its first inventory check until all have reached it.
	var start sync.WaitGroup
	start.Add(n)
	var mu sync.Mutex
	arrived := 0
	e.Upstream.OnItem = func() {
		mu.Lock()
		arrived++
		first := arrived <= n
		mu.Unlock()
		if first {
			start.Done()
			start.Wait()
		}
	}
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i, sh := range sheets {
		wg.Go(func() { _, errs[i] = e.Sheets.Approve(testkit.As(testenv.Admin), sh.ID) })
	}
	wg.Wait()
	approved := 0
	for _, err := range errs {
		switch p := problem.From(err); {
		case err == nil:
			approved++
		case p.Code != "items_unavailable" || p.Fields["item_ids.1"] != "unavailable" || len(p.Fields) != 1:
			t.Errorf("refusal: %v %v", err, p.Fields)
		}
	}
	if out := e.Published(t, "borrowing.sheet.v1", sheet.EventCheckedOut); approved != 1 || len(out) != 1 {
		t.Fatalf("%d approvals, %d checkouts", approved, len(out))
	}
	if audits := e.Audits(t, "borrowing.sheet.approve"); len(audits) != 1 {
		t.Fatalf("%d approvals audited", len(audits))
	}
}

// TestItemsFreedAfterLoan borrows the same item again each time a loan ends. The loans carry no
// other record than the sheets themselves, as those of databases older than the checkout lease.
func TestItemsFreedAfterLoan(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	items := e.Items(2)
	approve := func(sh sheet.Sheet, want string) {
		t.Helper()
		if _, err := e.Sheets.Approve(ctx, sh.ID); err != nil && code(err) != want || err == nil && want != "" {
			t.Fatalf("approve: %v, want %q", err, want)
		}
	}
	first := pending(t, e, e.MemberInput(items...))
	other := e.MemberInput(items[0])
	other.Borrower.MemberID = testenv.Other
	second, third, last := pending(t, e, other), pending(t, e, other), pending(t, e, e.ExternalInput(e.Person(t).ID, items[0]))

	approve(first, "")
	approve(second, "items_unavailable")
	// Partial return: only the returned item is free again.
	if _, err := e.Sheets.Return(ctx, first.ID, sheet.ReturnInput{ItemIDs: items[1:]}); err != nil {
		t.Fatal(err)
	}
	approve(second, "items_unavailable")
	if _, err := e.Sheets.Return(ctx, first.ID, sheet.ReturnInput{ItemIDs: items[:1]}); err != nil {
		t.Fatal(err)
	}
	approve(second, "")
	approve(third, "items_unavailable")
	if _, err := e.Sheets.Return(ctx, second.ID, sheet.ReturnInput{ItemIDs: items[:1]}); err != nil {
		t.Fatal(err)
	}
	// Neither a cancelled sheet nor the erasure of a borrower keeps an item.
	if _, err := e.Sheets.Cancel(ctx, third.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{testenv.Member, testenv.Other} {
		if done, err := e.Sheets.EraseMember(testenv.Service(), id); err != nil || !done {
			t.Fatalf("erase %v %v", done, err)
		}
	}
	approve(last, "")
}

// TestApprovalWaitsForCheckout checks that an approval waits while another replica saves one.
func TestApprovalWaitsForCheckout(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Admin)
	sh := pending(t, e, e.MemberInput(e.Items(1)...))
	l := lease.New(e.Store.DB, "borrowing-checkout", time.Minute)
	if ok, err := l.Acquire(ctx); !ok || err != nil {
		t.Fatalf("acquire %v %v", ok, err)
	}
	done := make(chan error, 1)
	go func() { _, err := e.Sheets.Approve(ctx, sh.ID); done <- err }()
	select {
	case err := <-done:
		t.Fatalf("approved during another checkout: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := l.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if ok, err := l.Acquire(ctx); !ok || err != nil {
		t.Fatalf("lease kept after the checkout: %v %v", ok, err)
	}
}
