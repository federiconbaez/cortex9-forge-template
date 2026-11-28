package sim

import "strings"

// KVAbsent is the output of a get on a key that was never written.
const KVAbsent = "-"

// KVPut and KVGet build the Input strings understood by KVModel. Keys and
// values must be non-empty tokens without whitespace; a value must not be
// KVAbsent. The model treats anything else as an illegal operation.
func KVPut(key, value string) string { return "put " + key + " " + value }

// KVGet builds the Input of a get.
func KVGet(key string) string { return "get " + key }

// KVModel is the tiny reference model: a map of registers, initially empty,
// checked per key. A completed get must return the last put value (or
// KVAbsent); puts return nothing. A pending get is accepted in any state.
func KVModel() Model {
	return Model{
		Init: func() string { return "" },
		Step: func(state string, op HistoryOp) (bool, string) {
			f := strings.Fields(op.Input)
			switch {
			case len(f) == 3 && f[0] == "put" && f[2] != KVAbsent:
				return true, "=" + f[2]
			case len(f) == 2 && f[0] == "get":
				if op.Pending {
					return true, state
				}
				if op.Output == KVAbsent {
					return state == "", state
				}
				return state == "="+op.Output, state
			}
			return false, state
		},
		Partition: func(op HistoryOp) string {
			f := strings.Fields(op.Input)
			if len(f) >= 2 {
				return f[1]
			}
			return ""
		},
	}
}
