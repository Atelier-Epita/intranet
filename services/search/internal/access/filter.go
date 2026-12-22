package access

import (
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

func term(field string, v any) map[string]any {
	return map[string]any{"term": map[string]any{field: v}}
}

func terms(field string, vs []string) map[string]any {
	return map[string]any{"terms": map[string]any{field: vs}}
}

var matchAll = map[string]any{"match_all": map[string]any{}}

// scopeConds returns the conditions selecting the documents of s (nil when s is empty).
func scopeConds(s authzclient.Scope) []any {
	if s.All {
		return []any{matchAll}
	}
	var out []any
	if len(s.Sites) > 0 {
		out = append(out, terms("site_id", s.Sites))
	}
	if len(s.Projects) > 0 {
		out = append(out, terms("project_id", s.Projects))
	}
	if len(s.IDs) > 0 {
		out = append(out, terms("id", s.IDs))
	}
	return out
}

// typed restricts conds (any of them) to type t; nil when conds is empty.
func typed(t string, conds []any) map[string]any {
	if len(conds) == 0 {
		return nil
	}
	return map[string]any{"bool": map[string]any{
		"filter": []any{term("type", t)}, "should": conds, "minimum_should_match": 1,
	}}
}

// filter returns the filter of type t for the request, nil when nothing is readable.
func (r *request) filter(t string) map[string]any {
	uid := r.p.SessionUserID()
	switch t {
	case model.TypeMember:
		// Any authenticated user sees the display names; API keys and services need the scope.
		if r.p.Kind == principal.KindUser {
			return typed(t, []any{matchAll})
		}
		return typed(t, scopeConds(r.scope(perms(r.p, t))))
	case model.TypeEvent:
		return typed(t, r.eventConds(uid))
	}
	rl, ok := rules[t]
	if !ok {
		return nil
	}
	conds := scopeConds(r.scope(perms(r.p, t)))
	if uid != "" {
		for _, f := range rl.owners {
			conds = append(conds, term(f, uid))
		}
	}
	return typed(t, conds)
}

// eventConds mirrors the events visibility rule (full details only): public events, the creator,
// invited users and roles, managers (update, manage_all in admin mode) and, when the event
// invites them, the holders of events.event.read_private on its scope.
func (r *request) eventConds(uid string) []any {
	conds := []any{term(fieldVisibility, "public")}
	if uid != "" {
		conds = append(conds, term(ownerFieldCreator, uid), term(ownerFieldInvitees, uid))
	}
	if len(r.roles.Global) > 0 {
		conds = append(conds, terms(fieldInviteeRoles, r.roles.Global))
	}
	if len(r.roles.Project) > 0 {
		conds = append(conds, terms(fieldInviteeProject, r.roles.Project))
	}
	manage := []string{PermEventUpdate}
	if r.p.AdminMode {
		manage = append(manage, PermEventManageAll)
	}
	conds = append(conds, scopeConds(r.scope(manage))...)
	if rp := scopeConds(r.scope([]string{PermEventPrivate})); len(rp) > 0 {
		conds = append(conds, map[string]any{"bool": map[string]any{
			"filter": []any{term(fieldReadPrivate, true)}, "should": rp, "minimum_should_match": 1,
		}})
	}
	return conds
}
