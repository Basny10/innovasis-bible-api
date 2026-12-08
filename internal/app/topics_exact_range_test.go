package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"reflect"
	"strings"
	"testing"
	"time"

	"innovasis-bible-api/internal/fakeprovider"
)

// rewritingProvider serves the fake provider, but passes the JSON array that
// answers a range request (".../{from}-{to}") of the given version through
// rewrite. version "" means every version.
func rewritingProvider(version string, rewrite func([]map[string]any) any) http.Handler {
	fake := fakeprovider.NewHandler(fakeprovider.Options{})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := httptest.NewRecorder()
		fake.ServeHTTP(rec, r)
		isRange := strings.Contains(path.Base(r.URL.Path), "-")
		inVersion := version == "" || strings.HasPrefix(r.URL.Path, "/api/read/"+version+"/")
		w.Header().Set("Content-Type", "application/json")
		if rec.Code != http.StatusOK || !isRange || !inVersion {
			w.WriteHeader(rec.Code)
			_, _ = w.Write(rec.Body.Bytes())
			return
		}
		var items []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(rewrite(items))
	})
}

type verseTuple struct {
	Book           string
	Chapter, Verse int
}

func tuplesOf(vs []verseJSON) []verseTuple {
	out := make([]verseTuple, len(vs))
	for i, v := range vs {
		out[i] = verseTuple{v.Book, v.Chapter, v.Verse}
	}
	return out
}

// I-T-18 (T-01): a provider whose nvi answers are incomplete or inexact must
// never make rv1960 and nvi return different references: the deviating
// version fails with 502 invalid_payload, the other one is unaffected.
func TestIntegrationVersionsNeverDiverge(t *testing.T) {
	t.Parallel()
	mutations := map[string]func([]map[string]any) any{
		"omits last verse (reviewer case)": func(items []map[string]any) any { return items[:len(items)-1] },
		"omits first verse":                func(items []map[string]any) any { return items[1:] },
		"gap in the middle": func(items []map[string]any) any {
			return append(append([]map[string]any{}, items[:1]...), items[2:]...)
		},
		"extra verse after the range": func(items []map[string]any) any {
			last := items[len(items)-1]
			extra := map[string]any{"verse": "[nvi] extra — texto de prueba", "number": last["number"].(float64) + 1, "id": 0}
			return append(items, extra)
		},
		"duplicated verse":   func(items []map[string]any) any { return append(items, items[len(items)-1]) },
		"object for a range": func(items []map[string]any) any { return items[0] },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			env := newTopicsEnvWithProvider(t, rewritingProvider("nvi", mutate), 2*time.Second)
			for _, id := range topicIDs {
				rv := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
				nvi := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses?version=nvi", "")

				// The invariant: two 200s always carry the same references.
				if rv.Code == http.StatusOK && nvi.Code == http.StatusOK {
					a, b := decode[versesBody](t, rv), decode[versesBody](t, nvi)
					if !reflect.DeepEqual(tuplesOf(a.Verses), tuplesOf(b.Verses)) {
						t.Fatalf("%s: rv1960 and nvi returned different references", id)
					}
				}

				// Every topic has at least one range, so nvi must fail as a whole.
				d := assertError(t, nvi, http.StatusBadGateway, "PROVIDER_ERROR")
				if d["reason"] != "invalid_payload" {
					t.Errorf("%s: details = %v", id, d)
				}
				if strings.Contains(nvi.Body.String(), `"verses"`) {
					t.Errorf("%s: partial list leaked: %s", id, nvi.Body.String())
				}

				if rv.Code != http.StatusOK {
					t.Fatalf("%s: rv1960 status %d: %s", id, rv.Code, rv.Body.String())
				}
				if got := len(decode[versesBody](t, rv).Verses); got != topicTotals[id] {
					t.Errorf("%s: rv1960 returned %d verses, want %d", id, got, topicTotals[id])
				}
			}
		})
	}
}

// I-T-19 (T-01): a provider that answers a single-verse object to every
// request, ranges included. Every topic has a range, so all of them fail.
func TestIntegrationObjectForEveryRange(t *testing.T) {
	t.Parallel()
	env := newTopicsEnvWithProvider(t, rewritingProvider("", func(items []map[string]any) any { return items[0] }), 2*time.Second)
	for _, id := range topicIDs {
		for _, q := range []string{"", "?version=nvi"} {
			rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses"+q, "")
			d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
			if d["reason"] != "invalid_payload" {
				t.Errorf("%s%s: details = %v", id, q, d)
			}
		}
	}
}

// The rewriting provider itself must be faithful when nothing is rewritten,
// otherwise the two tests above would prove nothing.
func TestRewritingProviderIdentity(t *testing.T) {
	t.Parallel()
	env := newTopicsEnvWithProvider(t, rewritingProvider("nvi", func(items []map[string]any) any { return items }), 2*time.Second)
	for _, id := range topicIDs {
		rv := getVerses(t, env, id, "")
		nvi := getVerses(t, env, id, "?version=nvi")
		if len(nvi.Verses) != topicTotals[id] || !reflect.DeepEqual(tuplesOf(rv.Verses), tuplesOf(nvi.Verses)) {
			t.Errorf("%s: identity rewrite changed the result", id)
		}
	}
}
