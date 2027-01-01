// Package smartshelf defines and evaluates the portable Smart Shelf v1
// filter format. Its semantics are mirrored by Liseur's Kotlin evaluator.
package smartshelf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

const Version = 1

const (
	MaxJSONBytes = 32 << 10
	MaxDepth     = 5
	MaxRules     = 100
	MaxTextBytes = 512
)

type Match string

const (
	MatchAll Match = "all"
	MatchAny Match = "any"
)

type Field string

const (
	FieldTitle                  Field = "title"
	FieldAuthor                 Field = "author"
	FieldSeries                 Field = "series"
	FieldSeriesPosition         Field = "series_position"
	FieldPublisher              Field = "publisher"
	FieldLanguage               Field = "language"
	FieldGenre                  Field = "genre"
	FieldSubject                Field = "subject"
	FieldTags                   Field = "tags"
	FieldPublicationYear        Field = "publication_year"
	FieldReadingStatus          Field = "reading_status"
	FieldReadingProgressPercent Field = "reading_progress_percent"
	FieldPersonalRating         Field = "personal_rating"
	FieldDateAdded              Field = "date_added"
	FieldLastRead               Field = "last_read"
	FieldCompletionDate         Field = "completion_date"
	FieldAudiobookAvailable     Field = "audiobook_available"
	FieldPageCount              Field = "page_count"
	FieldHasCover               Field = "has_cover"
	FieldHasDescription         Field = "has_description"
	FieldHasISBN                Field = "has_isbn"
	FieldLibrary                Field = "library"
	FieldSource                 Field = "source"
	FieldDownloadedEbook        Field = "downloaded_ebook"
	FieldDownloadedAudiobook    Field = "downloaded_audiobook"
	FieldNextUnreadInSeries     Field = "next_unread_in_series"
)

type Operator string

const (
	Equal       Operator = "equals"
	Contains    Operator = "contains"
	Excludes    Operator = "excludes"
	GreaterThan Operator = "greater_than"
	LessThan    Operator = "less_than"
	Between     Operator = "between"
	Empty       Operator = "empty"
	NotEmpty    Operator = "not_empty"
	WithinLast  Operator = "within_last_days"
	OlderThan   Operator = "older_than_days"
)

// Definition is the complete, versioned and portable definition stored by
// a shelf. Device-local predicates are valid in Android definitions but are
// rejected by server operations.
type Definition struct {
	Version int       `json:"version"`
	Filter  Group     `json:"filter"`
	Sort    SortOrder `json:"sort"`
}

type Group struct {
	Match      Match  `json:"match"`
	Conditions []Node `json:"conditions"`
}

type Node struct {
	Group    *Group          `json:"group,omitempty"`
	Field    Field           `json:"field,omitempty"`
	Operator Operator        `json:"operator,omitempty"`
	Value    json.RawMessage `json:"value,omitempty"`
}

type SortOrder struct {
	Field     Field  `json:"field"`
	Direction string `json:"direction"`
}

var ErrInvalidDefinition = errors.New("invalid smart shelf definition")

// Decode parses one definition and refuses unknown fields, trailing JSON,
// unsupported versions, operators and device-local conditions.
func Decode(raw []byte, allowDeviceLocal bool) (Definition, error) {
	if len(raw) == 0 || len(raw) > MaxJSONBytes {
		return Definition{}, fmt.Errorf("%w: JSON size must be 1..%d bytes", ErrInvalidDefinition, MaxJSONBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var definition Definition
	if err := dec.Decode(&definition); err != nil {
		return Definition{}, fmt.Errorf("%w: %v", ErrInvalidDefinition, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Definition{}, fmt.Errorf("%w: trailing JSON", ErrInvalidDefinition)
	}
	if err := validateConditionsArrays(raw); err != nil {
		return Definition{}, fmt.Errorf("%w: group conditions must be arrays", ErrInvalidDefinition)
	}
	if err := Validate(definition, allowDeviceLocal); err != nil {
		return Definition{}, err
	}
	return definition, nil
}

func validateConditionsArrays(raw []byte) error {
	var definition struct {
		Filter json.RawMessage `json:"filter"`
	}
	if err := json.Unmarshal(raw, &definition); err != nil {
		return err
	}
	if len(definition.Filter) == 0 {
		return nil
	}
	return validateGroupConditionsArray(definition.Filter)
}

func validateGroupConditionsArray(raw json.RawMessage) error {
	var group map[string]json.RawMessage
	if err := json.Unmarshal(raw, &group); err != nil {
		return err
	}
	conditions, ok := group["conditions"]
	if !ok || bytes.Equal(bytes.TrimSpace(conditions), []byte("null")) {
		return ErrInvalidDefinition
	}
	var nodes []json.RawMessage
	if err := json.Unmarshal(conditions, &nodes); err != nil || nodes == nil {
		return ErrInvalidDefinition
	}
	for _, rawNode := range nodes {
		var node map[string]json.RawMessage
		if err := json.Unmarshal(rawNode, &node); err != nil {
			return err
		}
		groupRaw, ok := node["group"]
		if !ok || bytes.Equal(bytes.TrimSpace(groupRaw), []byte("null")) {
			continue
		}
		if err := validateGroupConditionsArray(groupRaw); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks the entire tree before any part is evaluated or stored.
func Validate(definition Definition, allowDeviceLocal bool) error {
	if definition.Version != Version {
		return fmt.Errorf("%w: version %d is unsupported", ErrInvalidDefinition, definition.Version)
	}
	if !sortable(definition.Sort.Field) || (definition.Sort.Direction != "ascending" && definition.Sort.Direction != "descending") {
		return fmt.Errorf("%w: unsupported sort", ErrInvalidDefinition)
	}
	rules := 0
	if err := validateGroup(definition.Filter, 1, &rules, allowDeviceLocal); err != nil {
		return err
	}
	return nil
}

func validateGroup(group Group, depth int, rules *int, allowDeviceLocal bool) error {
	if depth > MaxDepth {
		return fmt.Errorf("%w: groups may be nested at most %d levels", ErrInvalidDefinition, MaxDepth)
	}
	if group.Match != MatchAll && group.Match != MatchAny {
		return fmt.Errorf("%w: group match must be all or any", ErrInvalidDefinition)
	}
	for _, node := range group.Conditions {
		if node.Group != nil {
			if node.Field != "" || node.Operator != "" || len(node.Value) != 0 {
				return fmt.Errorf("%w: a node cannot be both a group and a condition", ErrInvalidDefinition)
			}
			if err := validateGroup(*node.Group, depth+1, rules, allowDeviceLocal); err != nil {
				return err
			}
			continue
		}
		*rules++
		if *rules > MaxRules {
			return fmt.Errorf("%w: at most %d conditions are allowed", ErrInvalidDefinition, MaxRules)
		}
		needsValue := node.Operator != Empty && node.Operator != NotEmpty
		if node.Field == "" || (needsValue && len(node.Value) == 0) || (!needsValue && len(node.Value) != 0) || !operatorAllowed(node.Field, node.Operator) {
			return fmt.Errorf("%w: unsupported field, operator or missing value", ErrInvalidDefinition)
		}
		if !allowDeviceLocal && deviceLocal(node.Field) {
			return fmt.Errorf("%w: field %q is device-local", ErrInvalidDefinition, node.Field)
		}
		if err := validateValue(node); err != nil {
			return err
		}
	}
	return nil
}

func deviceLocal(field Field) bool {
	return field == FieldDownloadedEbook || field == FieldDownloadedAudiobook
}

func fieldKind(field Field) string {
	switch field {
	case FieldTitle, FieldAuthor, FieldSeries, FieldPublisher, FieldLanguage,
		FieldGenre, FieldSubject, FieldTags, FieldReadingStatus, FieldLibrary, FieldSource:
		return "text"
	case FieldSeriesPosition, FieldPublicationYear, FieldReadingProgressPercent,
		FieldPersonalRating, FieldPageCount:
		return "number"
	case FieldDateAdded, FieldLastRead, FieldCompletionDate:
		return "date"
	case FieldAudiobookAvailable, FieldHasCover, FieldHasDescription, FieldHasISBN,
		FieldDownloadedEbook, FieldDownloadedAudiobook, FieldNextUnreadInSeries:
		return "boolean"
	default:
		return ""
	}
}

func operatorAllowed(field Field, op Operator) bool {
	if field == FieldReadingStatus {
		return op == Equal || op == Empty || op == NotEmpty
	}
	kind := fieldKind(field)
	switch kind {
	case "text":
		return op == Equal || op == Contains || op == Excludes || op == Empty || op == NotEmpty
	case "number":
		return op == Equal || op == GreaterThan || op == LessThan || op == Between || op == Empty || op == NotEmpty
	case "date":
		return op == Equal || op == GreaterThan || op == LessThan || op == Between || op == Empty || op == NotEmpty || op == WithinLast || op == OlderThan
	case "boolean":
		return op == Equal || op == Empty || op == NotEmpty
	default:
		return false
	}
}

// Evaluator holds a validated definition for reuse across many books.
type Evaluator struct {
	definition Definition
}

// Compile validates once and returns an evaluator that can be reused for a
// whole library pass without revalidating each book.
func Compile(definition Definition, allowDeviceLocal bool) (Evaluator, error) {
	if err := Validate(definition, allowDeviceLocal); err != nil {
		return Evaluator{}, err
	}
	return Evaluator{definition: definition}, nil
}

func (e Evaluator) Matches(facts Facts, now time.Time) bool {
	return matchesGroup(e.definition.Filter, facts, now.UTC())
}

// RequiresSync reports whether filtering or sorting reads private account
// state. It is the native API scope gate as well as an MCP policy input.
func RequiresSync(definition Definition) bool {
	if privateReadingField(definition.Sort.Field) {
		return true
	}
	var groupHasPrivate func(Group) bool
	groupHasPrivate = func(group Group) bool {
		for _, node := range group.Conditions {
			if node.Group != nil {
				if groupHasPrivate(*node.Group) {
					return true
				}
				continue
			}
			if privateReadingField(node.Field) {
				return true
			}
		}
		return false
	}
	return groupHasPrivate(definition.Filter)
}

// RequiresMCPReading reports whether a shelf can reveal reading state in an
// MCP result. Personal ratings additionally require RequiresMCPReadingWrite.
func RequiresMCPReading(definition Definition) bool {
	return RequiresSync(definition)
}

// RequiresMCPReadingWrite reports whether the shelf uses the personal rating
// that MCP exposes only with its reading-write scope.
func RequiresMCPReadingWrite(definition Definition) bool {
	return hasField(definition.Filter, FieldPersonalRating) || definition.Sort.Field == FieldPersonalRating
}

// RequiresMCPMetadataWrite reports whether evaluation or ordering can reveal
// reader-specific metadata overrides.
func RequiresMCPMetadataWrite(definition Definition) bool {
	private := map[Field]bool{
		FieldTitle: true, FieldAuthor: true, FieldPublisher: true,
		FieldLanguage: true, FieldGenre: true, FieldSubject: true,
		FieldTags: true, FieldPublicationYear: true,
		FieldHasDescription: true, FieldHasISBN: true,
	}
	if private[definition.Sort.Field] {
		return true
	}
	var usesPrivate func(Group) bool
	usesPrivate = func(group Group) bool {
		for _, node := range group.Conditions {
			if node.Group != nil {
				if usesPrivate(*node.Group) {
					return true
				}
			} else if private[node.Field] {
				return true
			}
		}
		return false
	}
	return usesPrivate(definition.Filter)
}

func hasField(group Group, wanted Field) bool {
	for _, node := range group.Conditions {
		if node.Group != nil {
			if hasField(*node.Group, wanted) {
				return true
			}
		} else if node.Field == wanted {
			return true
		}
	}
	return false
}

func privateReadingField(field Field) bool {
	switch field {
	case FieldReadingStatus, FieldReadingProgressPercent, FieldPersonalRating,
		FieldLastRead, FieldCompletionDate, FieldNextUnreadInSeries:
		return true
	default:
		return false
	}
}

func sortable(field Field) bool {
	return field == FieldTitle || field == FieldAuthor || field == FieldSeries ||
		field == FieldSeriesPosition || field == FieldPublicationYear ||
		field == FieldReadingStatus || field == FieldPersonalRating ||
		field == FieldDateAdded || field == FieldLastRead ||
		field == FieldCompletionDate || field == FieldPageCount ||
		field == FieldLibrary || field == FieldSource
}

func validateValue(node Node) error {
	if node.Operator == Empty || node.Operator == NotEmpty {
		return nil
	}
	var value any
	if err := json.Unmarshal(node.Value, &value); err != nil {
		return fmt.Errorf("%w: invalid condition value", ErrInvalidDefinition)
	}
	switch node.Operator {
	case Equal:
		switch fieldKind(node.Field) {
		case "text":
			text, ok := value.(string)
			if !ok || len(text) > MaxTextBytes {
				return fmt.Errorf("%w: text values must be at most %d bytes", ErrInvalidDefinition, MaxTextBytes)
			}
			if node.Field == FieldReadingStatus && !readingStatus(text) {
				return fmt.Errorf("%w: unknown reading status", ErrInvalidDefinition)
			}
		case "number":
			if _, ok := finiteNumber(value); !ok {
				return fmt.Errorf("%w: number required", ErrInvalidDefinition)
			}
		case "date":
			if _, ok := parseDate(value); !ok {
				return fmt.Errorf("%w: dates must be RFC3339 timestamps", ErrInvalidDefinition)
			}
		case "boolean":
			if _, ok := value.(bool); !ok {
				return fmt.Errorf("%w: boolean required", ErrInvalidDefinition)
			}
		}
	case Contains, Excludes:
		text, ok := value.(string)
		if !ok || len(text) > MaxTextBytes {
			return fmt.Errorf("%w: text values must be at most %d bytes", ErrInvalidDefinition, MaxTextBytes)
		}
	case GreaterThan, LessThan:
		if fieldKind(node.Field) == "date" {
			if _, ok := parseDate(value); !ok {
				return fmt.Errorf("%w: dates must be RFC3339 timestamps", ErrInvalidDefinition)
			}
		} else if _, ok := finiteNumber(value); !ok {
			return fmt.Errorf("%w: number required", ErrInvalidDefinition)
		}
	case Between:
		rangeValue, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("%w: between needs min and max", ErrInvalidDefinition)
		}
		minValue, minOK := rangeValue["min"]
		maxValue, maxOK := rangeValue["max"]
		if !minOK || !maxOK {
			return fmt.Errorf("%w: between needs min and max", ErrInvalidDefinition)
		}
		if len(rangeValue) != 2 {
			return fmt.Errorf("%w: between only accepts min and max", ErrInvalidDefinition)
		}
		if fieldKind(node.Field) == "date" {
			low, lowOK := parseDate(minValue)
			high, highOK := parseDate(maxValue)
			if !lowOK || !highOK || low.After(high) {
				return fmt.Errorf("%w: invalid date range", ErrInvalidDefinition)
			}
		} else {
			low, lowOK := finiteNumber(minValue)
			high, highOK := finiteNumber(maxValue)
			if !lowOK || !highOK || low > high {
				return fmt.Errorf("%w: invalid number range", ErrInvalidDefinition)
			}
		}
	case WithinLast, OlderThan:
		days, ok := finiteNumber(value)
		if !ok || days < 1 || days > 36500 || math.Trunc(days) != days {
			return fmt.Errorf("%w: day count must be an integer from 1 to 36500", ErrInvalidDefinition)
		}
	}
	return nil
}

func readingStatus(value string) bool {
	switch value {
	case "ready_to_read", "unread", "want_to_read", "reading", "paused", "did_not_finish", "finished":
		return true
	default:
		return false
	}
}

func finiteNumber(value any) (float64, bool) {
	var n float64
	switch v := value.(type) {
	case float64:
		n = v
	case float32:
		n = float64(v)
	case int:
		n = float64(v)
	case int8:
		n = float64(v)
	case int16:
		n = float64(v)
	case int32:
		n = float64(v)
	case int64:
		n = float64(v)
	case uint:
		n = float64(v)
	case uint8:
		n = float64(v)
	case uint16:
		n = float64(v)
	case uint32:
		n = float64(v)
	case uint64:
		n = float64(v)
	default:
		return 0, false
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0)
}

func parseDate(value any) (time.Time, bool) {
	if t, ok := value.(time.Time); ok {
		return t.UTC(), true
	}
	s, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	return t.UTC(), err == nil
}

// Facts contains resolved values for one book. Multi-value metadata is a
// []string; absent or unknown values are omitted or nil.
type Facts map[Field]any

// Matches evaluates a validated definition with the supplied UTC clock.
func Matches(definition Definition, facts Facts, now time.Time) (bool, error) {
	evaluator, err := Compile(definition, true)
	if err != nil {
		return false, err
	}
	return evaluator.Matches(facts, now), nil
}

func matchesGroup(group Group, facts Facts, now time.Time) bool {
	if group.Match == MatchAll {
		for _, node := range group.Conditions {
			if !matchesNode(node, facts, now) {
				return false
			}
		}
		return true
	}
	for _, node := range group.Conditions {
		if matchesNode(node, facts, now) {
			return true
		}
	}
	return false
}

func matchesNode(node Node, facts Facts, now time.Time) bool {
	if node.Group != nil {
		return matchesGroup(*node.Group, facts, now)
	}
	var expected any
	_ = json.Unmarshal(node.Value, &expected)
	actual, present := facts[node.Field]
	if node.Operator == Empty {
		return !present || emptyValue(actual)
	}
	if node.Operator == NotEmpty {
		return present && !emptyValue(actual)
	}
	switch fieldKind(node.Field) {
	case "text":
		want, ok := expected.(string)
		if !ok {
			return false
		}
		values := textValues(actual)
		found := false
		for _, value := range values {
			if node.Operator == Equal {
				left := strings.ToLower(strings.TrimSpace(value))
				right := strings.ToLower(strings.TrimSpace(want))
				if node.Field == FieldReadingStatus {
					left = normalizeReadingStatus(left)
					right = normalizeReadingStatus(right)
				}
				if left == right {
					found = true
				}
			}
			if (node.Operator == Contains || node.Operator == Excludes) && strings.Contains(strings.ToLower(strings.TrimSpace(value)), strings.ToLower(strings.TrimSpace(want))) {
				found = true
			}
		}
		if node.Operator == Excludes {
			return !found
		}
		return found
	case "number":
		actualNumber, ok := finiteNumber(actual)
		if !ok {
			return false
		}
		switch node.Operator {
		case Equal, GreaterThan, LessThan:
			want, wantOK := finiteNumber(expected)
			if !wantOK {
				return false
			}
			if node.Operator == Equal {
				return actualNumber == want
			}
			if node.Operator == GreaterThan {
				return actualNumber > want
			}
			return actualNumber < want
		case Between:
			lowerBound, upperBound, rangeOK := numberRange(expected)
			return rangeOK && actualNumber >= lowerBound && actualNumber <= upperBound
		}
	case "boolean":
		actualBool, actualOK := actual.(bool)
		wantBool, wantOK := expected.(bool)
		return node.Operator == Equal && actualOK && wantOK && actualBool == wantBool
	case "date":
		actualDate, actualOK := parseDate(actual)
		if !actualOK {
			return false
		}
		switch node.Operator {
		case Equal, GreaterThan, LessThan:
			want, ok := parseDate(expected)
			if !ok {
				return false
			}
			if node.Operator == Equal {
				return actualDate.Equal(want)
			}
			if node.Operator == GreaterThan {
				return actualDate.After(want)
			}
			return actualDate.Before(want)
		case Between:
			rangeValue, ok := expected.(map[string]any)
			if !ok {
				return false
			}
			lowerBound, minOK := parseDate(rangeValue["min"])
			upperBound, maxOK := parseDate(rangeValue["max"])
			return minOK && maxOK && !actualDate.Before(lowerBound) && !actualDate.After(upperBound)
		case WithinLast, OlderThan:
			days, ok := finiteNumber(expected)
			if !ok {
				return false
			}
			cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
			if node.Operator == WithinLast {
				return !actualDate.Before(cutoff) && !actualDate.After(now)
			}
			return actualDate.Before(cutoff)
		}
	}
	return false
}

func emptyValue(value any) bool {
	if value == nil {
		return true
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []string:
		for _, item := range v {
			if strings.TrimSpace(item) != "" {
				return false
			}
		}
		return true
	case []any:
		for _, item := range v {
			if item != nil {
				if text, ok := item.(string); !ok || strings.TrimSpace(text) != "" {
					return false
				}
			}
		}
		return true
	default:
		return false
	}
}

func textValues(value any) []string {
	appendText := func(out []string, text string) []string {
		text = strings.TrimSpace(text)
		if text == "" {
			return out
		}
		return append(out, text)
	}
	switch v := value.(type) {
	case string:
		return appendText(nil, v)
	case []string:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = appendText(out, item)
		}
		return out
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if text, ok := item.(string); ok {
				out = appendText(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func normalizeReadingStatus(value string) string {
	if value == "ready_to_read" || value == "unread" {
		return "unread"
	}
	return value
}

func numberRange(value any) (float64, float64, bool) {
	rangeValue, ok := value.(map[string]any)
	if !ok {
		return 0, 0, false
	}
	lowerBound, minOK := finiteNumber(rangeValue["min"])
	upperBound, maxOK := finiteNumber(rangeValue["max"])
	return lowerBound, upperBound, minOK && maxOK && lowerBound <= upperBound
}
