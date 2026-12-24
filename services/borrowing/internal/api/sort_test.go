package api

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

func TestSortedLists(t *testing.T) {
	x := newAPI(t)
	for range 3 {
		if _, err := x.env.Sheets.Create(testkit.As(admin), x.env.MemberInput(x.env.Items(1)...)); err != nil {
			t.Fatal(err)
		}
		x.env.Person(t)
	}
	testkit.CheckSorts(t, x.API, admin, "/v1/borrowing/sheets", sheet.Sorts)
	testkit.CheckSorts(t, x.API, admin, "/v1/borrowing/persons", person.Sorts)
}
