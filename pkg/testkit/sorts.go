package testkit

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
)

// CheckSorts reads the list at path one item at a time in every sort order: each one must give all
// the items of the unsorted list, and a descending order the reverse of the ascending one.
func CheckSorts(t *testing.T, a *API, user, path string, sorts pagination.Sortable) {
	t.Helper()
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	get := func(query string) (ids []string, next string) {
		var p pagination.Page[struct {
			ID string `json:"id"`
		}]
		a.Expect(a.Call(http.MethodGet, path+sep+query, user, nil), http.StatusOK, &p)
		for _, v := range p.Items {
			ids = append(ids, v.ID)
		}
		return ids, p.NextCursor
	}
	all, _ := get("limit=200")
	if len(all) < 2 {
		t.Fatalf("%s: %d items, nothing to sort", path, len(all))
	}
	slices.Sort(all)
	for name := range sorts {
		var orders [2][]string
		for i, sort := range []string{name, "-" + name} {
			cursor := ""
			for range all {
				ids, next := get("limit=1&sort=" + sort + "&cursor=" + url.QueryEscape(cursor))
				orders[i] = append(orders[i], ids...)
				if cursor = next; next == "" {
					break
				}
			}
			if got := slices.Sorted(slices.Values(orders[i])); !slices.Equal(got, all) || cursor != "" {
				t.Errorf("%s by %s: %v, want every item of %v", path, sort, orders[i], all)
			}
		}
		slices.Reverse(orders[1])
		if !slices.Equal(orders[0], orders[1]) {
			t.Errorf("%s by %s: %v ascending, %v reversed descending", path, name, orders[0], orders[1])
		}
	}
	a.Expect(a.Call(http.MethodGet, path+sep+"sort=secret", user, nil), http.StatusUnprocessableEntity, nil)
}
