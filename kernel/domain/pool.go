package domain

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

// ExecutorPool is the executors that may play one playbook role (role_executor, §6.5, §6.17), in priority tiers: a turn
// goes to the first tier with an executor that can take it, and within a tier to the one with the fewest runs in
// flight, then the earlier one. JSON reads a single executor id ("exec", one tier of one), a list of ids (["a", "b"],
// one tier) and a list of tiers, each an id or a list of ids ([["a", "b"], "c"]). It is written back in the shortest of
// these forms (an id, a list of ids for one tier, a list of lists otherwise), so a mapping set before tiers existed
// reads and writes exactly as it did.
type ExecutorPool [][]string

var errPoolJSON = errors.New("an executor pool is an executor id, a list of executor ids, or a list of tiers (each an executor id or a list of them)")

// UnmarshalJSON reads an id, a list of ids, or a list of tiers.
func (p *ExecutorPool) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*p = ExecutorPool{{one}}
		return nil
	}
	var flat []string
	if err := json.Unmarshal(b, &flat); err == nil {
		*p = ExecutorPool{}
		if len(flat) > 0 {
			*p = ExecutorPool{flat}
		}
		return nil
	}
	var tiers []json.RawMessage
	if err := json.Unmarshal(b, &tiers); err != nil {
		return errPoolJSON
	}
	out := make(ExecutorPool, len(tiers))
	for i, t := range tiers {
		if json.Unmarshal(t, &one) == nil {
			out[i] = []string{one}
		} else if json.Unmarshal(t, &out[i]) != nil {
			return errPoolJSON
		}
	}
	*p = out
	return nil
}

// MarshalJSON writes a pool of one executor as its id, a pool of one tier as a list of ids, any other as a list of tiers.
func (p ExecutorPool) MarshalJSON() ([]byte, error) {
	switch {
	case len(p) == 1 && len(p[0]) == 1:
		return json.Marshal(p[0][0])
	case len(p) == 1:
		return json.Marshal(p[0])
	}
	return json.Marshal([][]string(p))
}

// MaxExecutorPool bounds the executors of one role (all tiers together).
const MaxExecutorPool = 16

// Executors are the pool's executors in order: tier by tier, each tier in its order.
func (p ExecutorPool) Executors() []string {
	var out []string
	for _, t := range p {
		out = append(out, t...)
	}
	return out
}

// Normalized trims every executor id.
func (p ExecutorPool) Normalized() ExecutorPool {
	out := make(ExecutorPool, len(p))
	for i, t := range p {
		out[i] = make([]string, len(t))
		for j, e := range t {
			out[i][j] = strings.TrimSpace(e)
		}
	}
	return out
}

// Check reports why the (normalized) pool cannot be used, empty when it can: 1 to 16 executor ids in all, no empty
// tier, none empty, none twice.
func (p ExecutorPool) Check() string {
	all := p.Executors()
	switch {
	case len(all) == 0:
		return "needs at least one executor id"
	case len(all) > MaxExecutorPool:
		return "takes at most 16 executors"
	}
	for _, t := range p {
		if len(t) == 0 {
			return "has an empty priority tier"
		}
	}
	for i, e := range all {
		if e == "" {
			return "has an empty executor id"
		}
		if slices.Contains(all[:i], e) {
			return "lists executor " + e + " twice"
		}
	}
	return ""
}
