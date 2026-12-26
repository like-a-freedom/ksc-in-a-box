package kscapiadapter

import (
	"context"
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func deviceFields() []DeviceField { return []DeviceField{DisplayName, FQDN, Status, LastSeen} }

func projectionFields(fields []DeviceField) []DeviceField {
	if fields == nil {
		return deviceFields()
	}
	return fields
}

func sortable(field DeviceField) bool { return field == DisplayName }

func validateProjection(fields []DeviceField) ([]string, error) {
	if len(fields) == 0 || len(fields) > len(deviceFields()) {
		return nil, &Error{Code: ErrInvalidRequest, Message: "invalid projection size", Path: "fields"}
	}
	attrs := make([]string, 0, len(fields))
	for i, field := range fields {
		if slices.Contains(fields[:i], field) {
			return nil, &Error{Code: ErrInvalidRequest, Message: "duplicate field", Path: "fields"}
		}
		switch field {
		case DisplayName:
			attrs = append(attrs, kscapi.AttrDisplayName)
		case Status:
			attrs = append(attrs, kscapi.AttrStatusID)
		case LastSeen:
			attrs = append(attrs, kscapi.AttrLastVisible)
		case FQDN:
			attrs = append(attrs, kscapi.AttrFQDN)
		default:
			return nil, &Error{Code: ErrUnsupportedField, Message: "field is not supported", Path: "fields"}
		}
	}
	return attrs, nil
}

// Keep the character class portable between Go and JSON Schema.
const filterValuePattern = `^[^?*\[\]\x00-\x1f\x7f-\x9f]+$`
const maxFilterLength = 256

var validLiteral = regexp.MustCompile(filterValuePattern)

func operators(field DeviceField) []string {
	if field == DisplayName {
		return []string{"eq"}
	}
	return []string{}
}

func (f *DeviceFilter) clone() *DeviceFilter {
	if f == nil {
		return nil
	}
	return new(*f)
}

func (f *DeviceFilter) validate() error {
	if f == nil {
		return nil
	}
	if !slices.Contains(operators(f.Field), f.Op) {
		return &Error{Code: ErrInvalidRequest, Message: "unsupported field or operator", Path: "filter"}
	}
	if !utf8.ValidString(f.Value) || utf8.RuneCountInString(f.Value) > maxFilterLength || !validLiteral.MatchString(f.Value) {
		return &Error{Code: ErrInvalidRequest, Message: "invalid literal", Path: "filter.value"}
	}
	return nil
}

// FieldQuery narrows discovery by exact public name and intended use.
// Use may be empty, "select", "filter" or "sort".
type FieldQuery struct {
	IncludeConstraints bool
	Name               DeviceField
	Use                string
}

// StringConstraints describes valid filter literals in Unicode code points.
type StringConstraints struct {
	MinLength int    `json:"minLength"`
	MaxLength int    `json:"maxLength"`
	Pattern   string `json:"pattern"`
}

// FieldDefinition describes a selectable field and its query capabilities.
type FieldDefinition struct {
	Constraints *StringConstraints
	ID          DeviceField
	Type        string
	Operators   []string
	Sortable    bool
}

// FieldPage contains the complete local result of DescribeFields.
type FieldPage struct {
	Items    []FieldDefinition
	Coverage Coverage
	HasMore  *bool
}

// DescribeFields reports adapter capabilities under the caller's policy.
// It never loads an inventory or establishes a KSC session.
func (d *Devices) DescribeFields(ctx context.Context, q FieldQuery) (page FieldPage, resultErr error) {
	if d == nil || d.client == nil {
		return page, configError("device operations require a configured client", nil)
	}
	if ctx == nil {
		return page, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	page.Coverage = CoverageUnknown
	defer func() { completeRead(trace, page.Coverage, len(page.Items), resultErr, nil) }()
	if !utf8.ValidString(string(q.Name)) || utf8.RuneCountInString(string(q.Name)) > 64 {
		return page, &Error{Code: ErrInvalidRequest, Message: "invalid field name", Path: "name"}
	}
	if q.IncludeConstraints && q.Name == "" {
		return page, &Error{Code: ErrInvalidRequest, Message: "constraints require a field name", Path: "name"}
	}
	switch q.Use {
	case "", "select", "filter", "sort":
	default:
		return page, &Error{Code: ErrInvalidRequest, Message: "invalid field use", Path: "use"}
	}
	c := d.client
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return page, err
	}
	defer finish()
	// Authorize the same candidate set even for an unknown name.
	if err := c.authorize(opCtx, Intent{Operation: OpListDeviceFields, Impact: ImpactRead, TargetGeneration: c.generation, Fields: deviceFields()}); err != nil {
		return page, err
	}
	page = FieldPage{Items: make([]FieldDefinition, 0, len(deviceFields())), Coverage: CoverageComplete, HasMore: boolValue(false)}
	for _, field := range deviceFields() {
		ops := operators(field)
		if (q.Name == "" || q.Name == field) && (q.Use == "" || q.Use == "select" || q.Use == "filter" && len(ops) > 0 || q.Use == "sort" && sortable(field)) {
			def := FieldDefinition{Sortable: sortable(field), ID: field, Type: "string", Operators: ops}
			if field == Status {
				def.Type = "status"
			}
			if field == LastSeen {
				def.Type = "date-time"
			}
			if q.IncludeConstraints && len(ops) > 0 {
				def.Constraints = &StringConstraints{MinLength: 1, MaxLength: maxFilterLength, Pattern: filterValuePattern}
			}
			page.Items = append(page.Items, def)
		}
	}
	return page, nil
}
