package conformance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type step struct {
	scenario, label, path, body, want, code, media string
	status                                         int
	race                                           *step
}

func object(v map[string]string) string { b, _ := json.Marshal(v); return string(b) }
func changed(body, key, value string) string {
	var v map[string]string
	_ = json.Unmarshal([]byte(body), &v)
	v[key] = value
	return object(v)
}
func omitted(body, key string) string {
	var v map[string]string
	_ = json.Unmarshal([]byte(body), &v)
	delete(v, key)
	return object(v)
}
func uuid() string {
	v := token()
	return v[:8] + "-" + v[8:12] + "-" + v[12:16] + "-" + v[16:20] + "-" + v[20:]
}
func buildPlan(reserved string) []step {
	var steps []step
	add := func(s, label, path, body string, status int, code, want string) {
		steps = append(steps, step{scenario: s, label: label, path: path, body: body, status: status, code: code, want: want, media: "application/json"})
	}
	put := func(s, label, path, body string) { add(s, label, path, body, 200, "", body) }
	bad := func(label, path, body string, status int, code string) {
		add("S-08", label, path, body, status, code, "")
	}
	t1, t2 := "/tenants/"+uuid(), "/tenants/"+uuid()
	oid, mid := uuid(), uuid()
	org := t1 + "/organizations/" + oid
	member := t1 + "/members/" + mid
	host := token() + ".example.test"
	domain := t1 + "/domains/" + host
	membership := org + "/members/" + mid
	tid := uuid()
	team := org + "/teams/" + tid
	teamMembership := team + "/members/" + mid
	tenantBody := object(map[string]string{"slug": "t-" + token(), "name": "Fixture", "status": "active"})
	orgBody := `{"slug":"workspace","name":"Fixture","status":"active"}`
	memberBody := `{"email":"fixture@example.test","display_name":"Fixture","tenant_role":"member","status":"active"}`
	teamBody := `{"slug":"platform","name":"Fixture","status":"active"}`
	bodies := []string{tenantBody, `{"status":"active"}`, orgBody, memberBody, `{"role":"member","status":"active"}`, teamBody, `{"status":"active"}`}
	paths := []string{t1, domain, org, member, membership, team, teamMembership}
	for i, path := range paths {
		put("S-06", fmt.Sprintf("create-%d", i), path, bodies[i])
		update := changed(bodies[i], "status", "suspended")
		switch i {
		case 0, 2, 5:
			update = changed(changed(update, "name", "Changed"), "slug", "changed-"+token())
		case 3:
			update = changed(changed(changed(update, "email", "changed@example.test"), "display_name", "Changed"), "tenant_role", "owner")
		case 4:
			update = changed(update, "role", "admin")
		}
		put("S-06", fmt.Sprintf("replace-%d", i), path, update)
		put("S-11", fmt.Sprintf("repeat-%d", i), path, update)
		put("S-06", fmt.Sprintf("reactivate-%d", i), path, bodies[i])
	}
	put("S-06", "clear-display-name", member, omitted(memberBody, "display_name"))
	// locale is optional: set, changed, and cleared by omission or emptiness.
	put("S-06", "set-locale", member, changed(memberBody, "locale", "pt-BR"))
	put("S-06", "change-locale", member, changed(memberBody, "locale", "zh-Hant-TW"))
	put("S-06", "clear-locale", member, memberBody)
	put("S-06", "unsupported-locale-kept", member, changed(memberBody, "locale", "es-419"))
	add("S-07", "locale-trimmed", member, changed(memberBody, "locale", "\u2003fr\u2003"), 200, "", changed(memberBody, "locale", "fr"))
	add("S-07", "empty-locale-omitted", member, changed(memberBody, "locale", "\u2003"), 200, "", memberBody)
	secondTeam := org + "/teams/" + uuid()
	put("S-06", "second-team", secondTeam, changed(teamBody, "slug", "second-"+token()))
	put("S-06", "member-in-second-team", secondTeam+"/members/"+mid, bodies[6])
	// Valid normalized no-ops must converge to the same wire representation.
	for i, path := range paths {
		var fields map[string]string
		_ = json.Unmarshal([]byte(bodies[i]), &fields)
		for key, value := range fields {
			if key == "status" && i == 3 {
				continue
			}
			if key == "slug" || key == "email" {
				value = strings.ToUpper(value)
			}
			fields[key] = "\u2003" + value + "\u2003"
		}
		add("S-07", fmt.Sprintf("normalize-%d", i), path, object(fields), 200, "", bodies[i])
		add("S-11", fmt.Sprintf("normalized-repeat-%d", i), path, object(fields), 200, "", bodies[i])
	}
	add("S-07", "hostname-case-and-space", t1+"/domains/"+url.PathEscape(" "+strings.ToUpper(host)+" "), bodies[1], 200, "", bodies[1])
	put("S-07", "unicode-preserved", org, changed(orgBody, "name", "e\u0301"))
	for i, path := range paths {
		for _, entry := range []struct{ label, body, code string }{
			{"unknown", strings.TrimSuffix(bodies[i], "}") + `,"unknown":true}`, "invalid_json"},
			{"empty", "{}", "invalid_representation"}, {"extra-value", bodies[i] + " {}", "invalid_json"},
			{"wrong-type", changed(bodies[i], "status", "active"), "invalid_json"},
			{"null", "null", "invalid_representation"},
			{"uppercase-status", changed(bodies[i], "status", "ACTIVE"), "invalid_representation"},
		} {
			if entry.label == "wrong-type" {
				entry.body = strings.Replace(entry.body, `"status":"active"`, `"status":true`, 1)
			}
			bad(fmt.Sprintf("%s-%d", entry.label, i), path, entry.body, 400, entry.code)
		}
		var fields map[string]any
		_ = json.Unmarshal([]byte(bodies[i]), &fields)
		for key := range fields {
			missing := omitted(bodies[i], key)
			if key != "display_name" {
				bad(fmt.Sprintf("missing-%d-%s", i, key), path, missing, 400, "invalid_representation")
			}
			var raw map[string]any
			_ = json.Unmarshal([]byte(bodies[i]), &raw)
			raw[key] = nil
			b, _ := json.Marshal(raw)
			bad(fmt.Sprintf("null-%d-%s", i, key), path, string(b), 400, "invalid_representation")
		}
	}
	bad("padded-member-status", member, changed(memberBody, "status", " active "), 400, "invalid_representation")
	for _, locale := range []string{"FR", "fr-fr", "fr_FR", "en-us", "english", "e", "fr-Latn-fr", "en-US-x-test", "zh-hant-TW", "de-CH-1996"} {
		bad("non-canonical-locale-"+locale, member, changed(memberBody, "locale", locale), 400, "invalid_representation")
	}
	var nullLocale map[string]any
	_ = json.Unmarshal([]byte(memberBody), &nullLocale)
	nullLocale["locale"] = nil
	nullLocaleBody, _ := json.Marshal(nullLocale)
	bad("null-locale", member, string(nullLocaleBody), 400, "invalid_representation")
	for _, role := range []struct{ path, body, key string }{{member, memberBody, "tenant_role"}, {membership, bodies[4], "role"}} {
		bad("uppercase-role", role.path, changed(role.body, role.key, "OWNER"), 400, "invalid_representation")
	}
	for _, media := range []string{"", "text/plain", "application/json; broken"} {
		bad("media-type", t1, tenantBody, 415, "unsupported_media_type")
		steps[len(steps)-1].media = media
	}
	put("S-08", "media-parameter", t1, tenantBody)
	steps[len(steps)-1].media = "application/json; charset=utf-8"
	for _, size := range []int{1 << 20, (1 << 20) + 1} {
		body := tenantBody + strings.Repeat(" ", size-len(tenantBody))
		if size == 1<<20 {
			add("S-08", "body-inclusive-limit", t1, body, 200, "", tenantBody)
		} else {
			bad("body-over-limit", t1, body, 400, "invalid_json")
		}
	}
	bad("malformed-json", t1, "{", 400, "invalid_json")
	for _, field := range []struct {
		path, body, key string
		limit           int
	}{{t1, tenantBody, "name", 200}, {org, orgBody, "name", 200}, {team, teamBody, "name", 200}, {member, memberBody, "display_name", 200}, {member, memberBody, "email", 320}, {t1, tenantBody, "slug", 63}, {org, orgBody, "slug", 63}, {team, teamBody, "slug", 63}} {
		for _, n := range []int{field.limit, field.limit + 1} {
			value := strings.Repeat("a", n)
			if field.key == "email" {
				value = "@" + value[1:]
			}
			body := changed(field.body, field.key, value)
			if n == field.limit {
				put("S-08", "inclusive-"+field.key, field.path, body)
			} else {
				bad("over-"+field.key, field.path, body, 400, "invalid_representation")
			}
		}
		put("S-08", "restore-"+field.key, field.path, field.body)
	}
	for _, n := range []int{100, 101} {
		body := changed(tenantBody, "name", strings.Repeat("é", n))
		if n == 100 {
			put("S-08", "multibyte-200", t1, body)
		} else {
			bad("multibyte-202", t1, body, 400, "invalid_representation")
		}
	}
	for _, field := range []struct {
		key   string
		limit int
	}{{"email", 320}, {"display_name", 200}} {
		value := strings.Repeat("é", field.limit/2)
		if field.key == "email" {
			value = "@a" + strings.Repeat("é", 159)
		}
		put("S-08", "multibyte-inclusive-"+field.key, member, changed(memberBody, field.key, value))
		bad("multibyte-over-"+field.key, member, changed(memberBody, field.key, value+"a"), 400, "invalid_representation")
		put("S-08", "multibyte-restore-"+field.key, member, memberBody)
	}

	for _, key := range []string{"name", "slug"} {
		bad("control-"+key, t1, changed(tenantBody, key, "a\x7fb"), 400, "invalid_representation")
	}
	for _, h := range []string{strings.Repeat("a", 63) + ".test", strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61)} {
		put("S-08", "hostname-inclusive-limit", t1+"/domains/"+h, bodies[1])
	}
	for _, h := range []string{strings.Repeat("a", 64) + ".test", strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 62)} {
		bad("hostname-over-limit", t1+"/domains/"+h, bodies[1], 400, "invalid_hostname")
	}
	put("S-09", "restore-tenant", t1, tenantBody)
	t2body := changed(tenantBody, "slug", "other-"+token())
	put("S-09", "second-tenant", t2, t2body)
	for _, suspended := range []bool{false, true} {
		if suspended {
			for i, p := range paths {
				put("S-09", "suspend-before-conflict", p, changed(bodies[i], "status", "suspended"))
			}
		}
		add("S-09", "tenant-slug-conflict", "/tenants/"+uuid(), tenantBody, 409, "conflict", "")
		add("S-09", "hostname-conflict", t2+"/domains/"+host, bodies[1], 409, "conflict", "")
		add("S-09", "organization-slug-conflict", t1+"/organizations/"+uuid(), orgBody, 409, "conflict", "")
		add("S-09", "member-email-conflict", t1+"/members/"+uuid(), memberBody, 409, "conflict", "")
		add("S-09", "foreign-organization-uuid", t2+"/organizations/"+oid, orgBody, 409, "conflict", "")
		add("S-09", "foreign-member-uuid", t2+"/members/"+mid, memberBody, 409, "conflict", "")
		add("S-09", "team-slug-conflict", org+"/teams/"+uuid(), teamBody, 409, "conflict", "")
	}
	foreignOrg, foreignMember := uuid(), uuid()
	put("S-09", "same-org-slug-other-tenant", t2+"/organizations/"+foreignOrg, orgBody)
	put("S-09", "same-email-other-tenant", t2+"/members/"+foreignMember, memberBody)
	org2 := t1 + "/organizations/" + uuid()
	put("S-09", "second-organization", org2, changed(orgBody, "slug", "other-"+token()))
	put("S-09", "same-team-slug-other-organization", org2+"/teams/"+uuid(), teamBody)
	add("S-09", "team-uuid-other-organization", org2+"/teams/"+tid, teamBody, 409, "conflict", "")
	add("S-09", "foreign-team-uuid", t2+"/organizations/"+foreignOrg+"/teams/"+tid, teamBody, 409, "conflict", "")
	for _, path := range []string{t1 + "/organizations/" + foreignOrg + "/members/" + mid, org + "/members/" + foreignMember, org + "/members/" + uuid(), t1 + "/organizations/" + uuid() + "/members/" + mid} {
		add("S-10", "foreign-or-missing-membership-parent", path, bodies[4], 404, "parent_not_found", "")
	}
	for i, family := range []string{"domains", "organizations", "members"} {
		key := uuid()
		if family == "domains" {
			key = token() + ".example.test"
		}
		// Fresh keys isolate missing-parent validation from reassignment conflicts.
		path := "/tenants/" + uuid() + "/" + family + "/" + key
		add("S-10", "missing-tenant-parent-"+family, path, bodies[i+1], 404, "parent_not_found", "")
	}
	for _, path := range []string{"/tenants/" + uuid() + "/organizations/" + uuid() + "/teams/" + uuid(), t1 + "/organizations/" + uuid() + "/teams/" + uuid()} {
		add("S-10", "missing-team-parent", path, teamBody, 404, "parent_not_found", "")
	}
	outsider := t1 + "/members/" + uuid()
	put("S-10", "member-without-organization-membership", outsider, changed(memberBody, "email", "outsider@example.test"))
	// A team membership needs both its team in this organization and the member's organization membership.
	for _, path := range []string{org + "/teams/" + uuid() + "/members/" + mid, org2 + "/teams/" + tid + "/members/" + mid, team + "/members/" + outsider[strings.LastIndex(outsider, "/")+1:], team + "/members/" + uuid()} {
		add("S-10", "missing-team-membership-parent", path, bodies[6], 404, "parent_not_found", "")
	}
	put("S-10", "suspend-parent-membership", membership, changed(bodies[4], "status", "suspended"))
	put("S-10", "suspended-parent-membership-allowed", teamMembership, bodies[6])
	add("S-10", "invalid-team-key", org+"/teams/"+strings.ToUpper(uuid()), teamBody, 400, "invalid_representation", "")
	for _, id := range []string{"invalid", strings.ToUpper("abcdefab-1234-1234-1234-abcdefabcdef"), "%20" + uuid()} {
		add("S-10", "invalid-key", "/tenants/"+id, tenantBody, 400, "invalid_representation", "")
	}
	for _, h := range []string{reserved, "127.0.0.1", "example.test:443", "example.test.", "é.test", "-invalid.test"} {
		add("S-10", "invalid-hostname", t1+"/domains/"+url.PathEscape(h), bodies[1], 400, "invalid_hostname", "")
	}
	// Each owner test uses a fresh scope so earlier rejected or faulty writes cannot mask it.
	for _, scope := range []string{"tenant", "organization"} {
		for _, mode := range []string{"demote", "suspend", "mixed", "inactive-second"} {
			t := "/tenants/" + uuid()
			o := t + "/organizations/" + uuid()
			a, b := uuid(), uuid()
			put("S-12", "bootstrap-tenant", t, changed(tenantBody, "slug", "owner-"+token()))
			put("S-12", "bootstrap-organization", o, orgBody)
			ma, mb := t+"/members/"+a, t+"/members/"+b
			ba, bb := memberBody, changed(memberBody, "email", "second@example.test")
			put("S-12", "bootstrap-member", ma, ba)
			put("S-12", "bootstrap-second-member", mb, bb)
			key := "tenant_role"
			if scope == "organization" {
				ma, mb = o+"/members/"+a, o+"/members/"+b
				ba, bb = bodies[4], bodies[4]
				key = "role"
				put("S-12", "bootstrap-membership", ma, ba)
				put("S-12", "bootstrap-second-membership", mb, bb)
			}
			ba, bb = changed(ba, key, "owner"), changed(bb, key, "owner")
			put("S-12", "first-owner-"+scope, ma, ba)
			for _, remove := range []string{changed(ba, key, "member"), changed(ba, "status", "suspended")} {
				add("S-12", "last-owner-"+scope, ma, remove, 409, "last_owner", "")
			}
			if mode == "inactive-second" {
				put("S-13", "inactive-second-owner-"+scope, mb, changed(bb, "status", "suspended"))
				add("S-13", "inactive-owner-does-not-count-"+scope, ma, changed(ba, key, "member"), 409, "last_owner", "")
				continue
			}
			put("S-12", "second-owner-"+scope, mb, bb)
			da, db := changed(ba, key, "member"), changed(bb, key, "member")
			if mode == "suspend" || mode == "mixed" {
				db = changed(bb, "status", "suspended")
			}
			if mode == "suspend" {
				da = changed(ba, "status", "suspended")
			}
			put("S-12", "removal-with-second-owner-"+scope, ma, da)
			put("S-12", "restore-two-owners-"+scope, ma, ba)
			race := step{scenario: "S-13", label: "concurrent-" + scope + "-" + mode, path: ma, body: da, media: "application/json", race: &step{path: mb, body: db, media: "application/json"}}
			steps = append(steps, race)
			put("S-12", "parent-suspension", t, changed(changed(tenantBody, "slug", "owner-parent-"+token()), "status", "suspended"))
			put("S-12", "organization-suspension", o, changed(orgBody, "status", "suspended"))
		}
	}
	return steps
}

func (r *runner) execute(ctx context.Context, steps []step) {
	for i, s := range steps {
		if r.report.ExitCode == 2 || ctx.Err() != nil {
			for _, pending := range steps[i:] {
				r.add(pending.scenario, pending.label, "completed request", "execution stopped", "blocked")
			}
			r.report.ExitCode = 2
			return
		}
		if s.race != nil {
			r.concurrent(ctx, s)
			continue
		}
		res := r.call(ctx, r.client, "PUT", s.path, s.body, s.media, nil)
		if !r.transport(s.scenario, s.label, res) {
			continue
		}
		valid := res.status == s.status && validMetadata(res)
		if s.code != "" {
			valid = valid && errorBody(res, s.code)
		} else {
			valid = valid && equalJSON(res.body, s.want)
		}
		state := "failed"
		if valid {
			state = "passed"
		}
		r.add(s.scenario, s.label, fmt.Sprintf("HTTP %d %s; exact body and request ID", s.status, s.code), fmt.Sprintf("HTTP %d; matched=%t", res.status, valid), state)
	}
}
func (r *runner) concurrent(ctx context.Context, s step) {
	var results [2]response
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, item := range []step{s, *s.race} {
		req, err := http.NewRequestWithContext(ctx, "PUT", strings.TrimRight(r.cfg.BaseURL, "/")+item.path, strings.NewReader(item.body))
		if err != nil {
			r.report.ExitCode = 2
			return
		}
		req.Header.Set("Content-Type", "application/json")
		r.report.Writes++
		wg.Add(1)
		go func() { defer wg.Done(); <-start; results[i] = send(r.client, req) }()
	}
	close(start)
	wg.Wait()
	a, b := results[0], results[1]
	if !r.transport(s.scenario, s.label, a) || !r.transport(s.scenario, s.label, b) {
		return
	}
	valid := validMetadata(a) && validMetadata(b) && ((a.status == 200 && equalJSON(a.body, s.body) && b.status == 409 && errorBody(b, "last_owner")) || (b.status == 200 && equalJSON(b.body, s.race.body) && a.status == 409 && errorBody(a, "last_owner")))
	r.check(s.scenario, s.label, "one 200 and one 409 last_owner", valid)
}
