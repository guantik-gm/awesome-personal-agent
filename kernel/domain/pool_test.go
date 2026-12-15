package domain

import (
	"encoding/json"
	"fmt"
	"testing"
)

// A role mapping written before pools (a single executor id) or before tiers (a list of ids, one tier) reads and is
// written back byte for byte; tiers read from lists of ids or single ids and are written as a list of lists; anything
// else is refused.
func TestExecutorPoolJSON(t *testing.T) {
	for in, want := range map[string]string{
		`{"impl":"exe-a"}`:                 `{"impl":"exe-a"}`,
		`{"impl":["exe-a"]}`:               `{"impl":"exe-a"}`,
		`{"impl":["exe-b","exe-a"]}`:       `{"impl":["exe-b","exe-a"]}`,
		`{"impl":[]}`:                      `{"impl":[]}`,
		`{"impl":[["exe-a"]]}`:             `{"impl":"exe-a"}`,
		`{"impl":[["exe-a","exe-b"]]}`:     `{"impl":["exe-a","exe-b"]}`,
		`{"impl":[["exe-a","exe-b"],"c"]}`: `{"impl":[["exe-a","exe-b"],["c"]]}`,
		`{"impl":["a",["b"],["c","d"]]}`:   `{"impl":[["a"],["b"],["c","d"]]}`,
	} {
		var m map[string]ExecutorPool
		if err := json.Unmarshal([]byte(in), &m); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if out, _ := json.Marshal(m); string(out) != want {
			t.Errorf("%s: written as %s, want %s", in, out, want)
		}
	}
	for _, in := range []string{`{"impl":3}`, `{"impl":["a",3]}`, `{"impl":[["a",["b"]]]}`} {
		var m map[string]ExecutorPool
		if err := json.Unmarshal([]byte(in), &m); err == nil {
			t.Errorf("%s read as a pool", in)
		}
	}
}

// A pool needs 1 to 16 executor ids in all, no empty tier, none empty (after trimming) and none twice, across tiers too.
func TestExecutorPoolCheck(t *testing.T) {
	for _, c := range []struct {
		pool ExecutorPool
		ok   bool
	}{{ExecutorPool{{"a"}}, true}, {ExecutorPool{{" a ", "b"}}, true}, {ExecutorPool{{"a", "b"}, {"c"}}, true},
		{nil, false}, {ExecutorPool{{"a", " "}}, false}, {ExecutorPool{{"a", "b", " a"}}, false},
		{ExecutorPool{{"a"}, {}}, false}, {ExecutorPool{{"a", "b"}, {"c", "a"}}, false},
		{ExecutorPool{make([]string, 9), make([]string, 8)}, false}} {
		if got := c.pool.Normalized().Check() == ""; got != c.ok {
			t.Errorf("%q: accepted %v, want %v", c.pool, got, c.ok)
		}
	}
	if got := fmt.Sprint(ExecutorPool{{"a", "b"}, {"c"}}.Executors()); got != "[a b c]" {
		t.Errorf("executors in order: %s", got)
	}
}
