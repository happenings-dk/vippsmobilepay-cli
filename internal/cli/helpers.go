package cli

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// queryFromFlags reads repeatable --query key=value pairs into url.Values.
func queryFromFlags(cmd *cobra.Command) (url.Values, error) {
	pairs, err := cmd.Flags().GetStringArray("query")
	if err != nil {
		return nil, nil //nolint:nilerr // flag not defined on this command
	}
	values := url.Values{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			return nil, fmt.Errorf("invalid --query %q, want key=value", p)
		}
		values.Add(k, v)
	}
	return values, nil
}

// bodyFromFlags builds a JSON request body from --data (raw JSON) or repeatable
// --field key=value pairs. --data wins when both are set. Returns nil when
// neither is provided.
func bodyFromFlags(cmd *cobra.Command) (json.RawMessage, error) {
	if data, _ := cmd.Flags().GetString("data"); strings.TrimSpace(data) != "" {
		if !json.Valid([]byte(data)) {
			return nil, fmt.Errorf("--data is not valid JSON")
		}
		return json.RawMessage(data), nil
	}

	fields, _ := cmd.Flags().GetStringArray("field")
	if len(fields) == 0 {
		return nil, nil
	}

	obj := make(map[string]json.RawMessage, len(fields))
	for _, f := range fields {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			return nil, fmt.Errorf("invalid --field %q, want key=value", f)
		}
		obj[k] = coerceValue(v)
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, fmt.Errorf("encode fields: %w", err)
	}
	return raw, nil
}

// coerceValue turns a flag string into the most natural JSON value: valid JSON
// literals (numbers, booleans, null, objects, arrays) pass through; everything
// else becomes a JSON string.
func coerceValue(v string) json.RawMessage {
	switch {
	case v == "true" || v == "false" || v == "null":
		return json.RawMessage(v)
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return json.RawMessage(v)
	}
	if (strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}")) ||
		(strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]")) {
		if json.Valid([]byte(v)) {
			return json.RawMessage(v)
		}
	}
	encoded, _ := json.Marshal(v)
	return json.RawMessage(encoded)
}

// mergeAmount injects an "amount" field (minor units) into a JSON body when
// amount >= 0, preserving any other fields already present.
func mergeAmount(body json.RawMessage, amount int64) (json.RawMessage, error) {
	if amount < 0 {
		return body, nil
	}
	obj := map[string]json.RawMessage{}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &obj); err != nil {
			return nil, fmt.Errorf("merge amount: body is not a JSON object: %w", err)
		}
	}
	obj["amount"] = json.RawMessage(strconv.FormatInt(amount, 10))
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, fmt.Errorf("encode body: %w", err)
	}
	return raw, nil
}
