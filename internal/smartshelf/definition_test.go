package smartshelf

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	Name        string          `json:"name"`
	Now         string          `json:"now"`
	Definition  json.RawMessage `json:"definition"`
	Facts       Facts           `json:"facts"`
	Matches     bool            `json:"matches"`
	ServerValid *bool           `json:"server_valid"`
}

func TestSharedV1Fixtures(t *testing.T) {
	raw, err := os.ReadFile("testdata/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []fixture
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			definition, err := Decode(tc.Definition, true)
			if err != nil {
				t.Fatal(err)
			}
			now, err := time.Parse(time.RFC3339Nano, tc.Now)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Matches(definition, tc.Facts, now)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Matches {
				t.Fatalf("matches = %v, want %v", got, tc.Matches)
			}
			if tc.ServerValid != nil {
				_, serverErr := Decode(tc.Definition, false)
				if (serverErr == nil) != *tc.ServerValid {
					t.Fatalf("server validity = %v, want %v (err %v)", serverErr == nil, *tc.ServerValid, serverErr)
				}
			}
		})
	}
}

func TestDefinitionRejectsUnknownOrExcessiveInput(t *testing.T) {
	invalid := []string{
		`{"version":1,"filter":{"match":"all","conditions":null},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all"},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"group":{"match":"all","conditions":null}}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":2,"filter":{"match":"all","conditions":[]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"title","operator":"regex","value":"x"}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"unsupported","operator":"empty"}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"reading_status","operator":"equals","value":"automatic"}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"reading_status","operator":"contains","value":"read"}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"title","operator":"empty","value":null}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"date_added","operator":"equals","value":1700000000}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"filter":{"match":"all","conditions":[{"field":"page_count","operator":"between","value":{"min":5,"max":1}}]},"sort":{"field":"title","direction":"ascending"}}`,
		`{"version":1,"extra":true,"filter":{"match":"all","conditions":[]},"sort":{"field":"title","direction":"ascending"}}`,
	}
	for _, raw := range invalid {
		if _, err := Decode([]byte(raw), true); err == nil {
			t.Fatalf("accepted invalid definition %s", raw)
		}
	}
	if _, err := Decode([]byte(`{"version":1,"filter":{"match":"all","conditions":[]},"sort":{"field":"title","direction":"ascending"}} {}`), true); err == nil {
		t.Fatal("accepted trailing JSON")
	}
	if _, err := Decode([]byte(strings.Repeat("x", MaxJSONBytes+1)), true); err == nil {
		t.Fatal("accepted JSON over the size limit")
	}
}

func TestDefinitionRoundTripAndLimits(t *testing.T) {
	raw := []byte(`{"version":1,"filter":{"match":"all","conditions":[{"field":"title","operator":"contains","value":"Le Guin"}]},"sort":{"field":"date_added","direction":"descending"}}`)
	definition, err := Decode(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded, true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(definition, decoded) {
		t.Fatalf("round trip changed definition: %#v != %#v", definition, decoded)
	}

	groupAtDepth := func(depth int) Group {
		group := Group{Match: MatchAll}
		for i := 1; i < depth; i++ {
			nested := group
			group = Group{Match: MatchAll, Conditions: []Node{{Group: &nested}}}
		}
		return group
	}
	if err := Validate(Definition{Version: Version, Filter: groupAtDepth(MaxDepth), Sort: SortOrder{Field: FieldTitle, Direction: "ascending"}}, true); err != nil {
		t.Fatalf("max depth rejected: %v", err)
	}
	if err := Validate(Definition{Version: Version, Filter: groupAtDepth(MaxDepth + 1), Sort: SortOrder{Field: FieldTitle, Direction: "ascending"}}, true); err == nil {
		t.Fatal("accepted group beyond max depth")
	}

	condition := Node{Field: FieldTitle, Operator: Empty}
	rules := make([]Node, MaxRules)
	for i := range rules {
		rules[i] = condition
	}
	definition.Filter = Group{Match: MatchAll, Conditions: rules}
	if err := Validate(definition, true); err != nil {
		t.Fatalf("max rules rejected: %v", err)
	}
	definition.Filter.Conditions = append(rules, condition)
	if err := Validate(definition, true); err == nil {
		t.Fatal("accepted one rule over max")
	}

	if _, err := Decode([]byte(strings.Replace(string(raw), "Le Guin", strings.Repeat("é", 256), 1)), true); err != nil {
		t.Fatalf("512-byte UTF-8 text rejected: %v", err)
	}
	if _, err := Decode([]byte(strings.Replace(string(raw), "Le Guin", strings.Repeat("é", 257), 1)), true); err == nil {
		t.Fatal("accepted text over 512 UTF-8 bytes")
	}
}

func TestPrivateFieldScopeRequirementsIncludeSorting(t *testing.T) {
	definition, err := Decode([]byte(`{"version":1,"filter":{"match":"all","conditions":[{"group":{"match":"any","conditions":[{"field":"next_unread_in_series","operator":"equals","value":true}]}}]},"sort":{"field":"date_added","direction":"descending"}}`), true)
	if err != nil {
		t.Fatal(err)
	}
	if !RequiresSync(definition) || !RequiresMCPReading(definition) {
		t.Fatal("next unread did not require reading access")
	}

	ratingSort := definition
	ratingSort.Filter = Group{Match: MatchAll}
	ratingSort.Sort.Field = FieldPersonalRating
	if !RequiresSync(ratingSort) || !RequiresMCPReadingWrite(ratingSort) {
		t.Fatal("rating sort did not require private rating access")
	}

	publicSort := definition
	publicSort.Filter = Group{Match: MatchAll}
	publicSort.Sort.Field = FieldDateAdded
	if RequiresSync(publicSort) || RequiresMCPReadingWrite(publicSort) {
		t.Fatal("catalog-only sort required reading access")
	}
}
