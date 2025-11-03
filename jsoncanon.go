package golden

import (
	"bytes"
	"encoding/json"
	"sort"
)

// CanonicalJSON serializes v once, rehydrates into a generic value with UseNumber,
// normalizes it (sorting object keys), and pretty-encodes deterministically.
func CanonicalJSON(v any) ([]byte, error) {
	// 1) Serialize once with standard json.Marshal
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	// 2) Rehydrate into interface{} with UseNumber (avoid float drift)
	var g any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&g); err != nil {
		return nil, err
	}

	// 3) Normalize key order (maps) recursively (no re-marshal loops)
	n := normalize(g)

	// 4) Encode with stable, pretty JSON (no trailing newline)
	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	out := bytes.TrimRight(buf.Bytes(), "\n")
	return out, nil
}

// normalize walks generic JSON values and converts map[string]any
// into orderedMap with keys sorted; arrays are normalized element-wise.
func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		// Collect and sort keys
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		m := make(map[string]any, len(t))
		for _, k := range keys {
			m[k] = normalize(t[k])
		}
		return orderedMap{M: m, K: keys}
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = normalize(t[i])
		}
		return out
	// Primitives (json.Number, string, bool, nil, etc.) pass through as-is
	default:
		return v
	}
}

// orderedMap preserves key order during JSON marshaling.
// Values are already normalized.
type orderedMap struct {
	M map[string]any
	K []string
}

func (o orderedMap) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range o.K {
		kb, _ := json.Marshal(k)
		vb, err := json.Marshal(o.M[k])
		if err != nil {
			return nil, err
		}
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}
