package kscapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// ErrParentLocked is returned when an edit targets a setting locked by a parent policy.
var ErrParentLocked = errors.New("kscapi: setting path is locked by a parent policy")

// EditOp identifies one typed settings-storage edit operation.
type EditOp string

const (
	EditSet        EditOp = "set"
	EditRemove     EditOp = "remove"
	EditAppend     EditOp = "append"
	EditRemoveItem EditOp = "remove_item"
	EditInherit    EditOp = "inherit"
	EditLock       EditOp = "lock"
	EditUnlock     EditOp = "unlock"
)

// LockState controls KSC policy lock metadata.
type LockState string

const (
	LockUnchanged LockState = ""
	LockLocked    LockState = "locked"
	LockUnlocked  LockState = "unlocked"
)

// SettingEdit addresses one path inside an explicit KSC settings section.
type SettingEdit struct {
	Section string
	Path    string
	Op      EditOp
	Value   any
	ItemKey string
	Lock    LockState
}

// SectionEditPlan is the validated deep-copied section state and chosen SsContents method.
type SectionEditPlan struct {
	Section           string
	Updated           map[string]any
	Locks             map[string]LockState
	RecommendedMethod string
}

// SettingsOps decouples the pure edit engine from native SsContents RPC wiring.
type SettingsOps struct {
	Read       func(ctx context.Context, section string) (data map[string]any, parentLocks map[string]bool, err error)
	Write      func(ctx context.Context, method, section string, updated map[string]any, locks map[string]LockState) error
	ApplyAsync func(ctx context.Context) (revision string, err error)
	Apply      func(ctx context.Context) error
	Release    func(ctx context.Context) error
}

// ParseJSONPointer parses and unescapes an RFC 6901 JSON Pointer.
func ParseJSONPointer(pointer string) ([]string, error) {
	if pointer == "" || !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("invalid RFC 6901 pointer %q", pointer)
	}
	parts := strings.Split(pointer[1:], "/")
	out := make([]string, len(parts))
	for i, part := range parts {
		if strings.Contains(part, "~") {
			var b strings.Builder
			b.Grow(len(part))
			for j := 0; j < len(part); j++ {
				if part[j] != '~' {
					b.WriteByte(part[j])
					continue
				}
				if j+1 >= len(part) {
					return nil, fmt.Errorf("dangling escape in pointer %q", pointer)
				}
				switch part[j+1] {
				case '0':
					b.WriteByte('~')
				case '1':
					b.WriteByte('/')
				default:
					return nil, fmt.Errorf("invalid escape in pointer %q", pointer)
				}
				j++
			}
			out[i] = b.String()
			continue
		}
		out[i] = part
	}
	return out, nil
}

// ApplySectionEdits validates and applies edits to a deep copy of current while
// preserving unknown siblings, concat-array metadata, lock flags and encrypted blobs.
func ApplySectionEdits(section string, current map[string]any, parentLocks map[string]bool, edits []SettingEdit, cataloguedNew map[string]bool) (SectionEditPlan, error) {
	if section == "" {
		return SectionEditPlan{}, errors.New("kscapi: section name is required")
	}
	if len(edits) == 0 {
		return SectionEditPlan{}, errors.New("kscapi: at least one edit is required")
	}
	updated, err := deepCloneMap(current)
	if err != nil {
		return SectionEditPlan{}, err
	}
	locks := make(map[string]LockState)
	hasNew := false
	hasDelete := false
	hasUpdate := false

	for _, edit := range edits {
		if edit.Section != section {
			return SectionEditPlan{}, fmt.Errorf("edit section %q does not match %q", edit.Section, section)
		}
		tokens, err := ParseJSONPointer(edit.Path)
		if err != nil {
			return SectionEditPlan{}, err
		}
		if parentLocks[edit.Path] {
			return SectionEditPlan{}, fmt.Errorf("%w: %s", ErrParentLocked, edit.Path)
		}
		if edit.Op == EditInherit && edit.Lock != LockUnchanged {
			return SectionEditPlan{}, errors.New("inherit cannot be combined with explicit lock state")
		}
		parent, leaf, err := walkParent(updated, tokens)
		if err != nil {
			return SectionEditPlan{}, err
		}
		existing, exists := parent[leaf]

		switch edit.Op {
		case EditSet:
			if edit.Value == nil {
				return SectionEditPlan{}, errors.New("settings edit value cannot be null")
			}
			if !exists {
				if !cataloguedNew[edit.Path] {
					return SectionEditPlan{}, fmt.Errorf("absent path %q is not catalogued", edit.Path)
				}
				hasNew = true
			} else {
				if !compatibleType(existing, edit.Value) {
					return SectionEditPlan{}, fmt.Errorf("type mismatch at %q", edit.Path)
				}
				hasUpdate = true
			}
			parent[leaf] = edit.Value
			if edit.Lock != LockUnchanged {
				locks[edit.Path] = edit.Lock
			}
		case EditRemove:
			if !exists {
				return SectionEditPlan{}, fmt.Errorf("cannot remove absent path %q", edit.Path)
			}
			delete(parent, leaf)
			hasDelete = true
		case EditAppend:
			container, items, err := concatArray(existing, edit.Path)
			if err != nil {
				return SectionEditPlan{}, err
			}
			container["items"] = append(items, edit.Value)
			hasUpdate = true
		case EditRemoveItem:
			if edit.ItemKey == "" {
				return SectionEditPlan{}, errors.New("remove_item requires non-empty ItemKey")
			}
			container, items, err := concatArray(existing, edit.Path)
			if err != nil {
				return SectionEditPlan{}, err
			}
			filtered := make([]any, 0, len(items))
			removed := false
			for _, item := range items {
				m, ok := item.(map[string]any)
				if ok && m[AttrConcatItemName] == edit.ItemKey {
					removed = true
					continue
				}
				filtered = append(filtered, item)
			}
			if !removed {
				return SectionEditPlan{}, fmt.Errorf("concat array item %q not found at %q", edit.ItemKey, edit.Path)
			}
			container["items"] = filtered
			hasUpdate = true
		case EditInherit:
			if !exists {
				return SectionEditPlan{}, fmt.Errorf("cannot inherit absent path %q", edit.Path)
			}
			locks[edit.Path] = LockUnchanged
			hasUpdate = true
		case EditLock:
			if !exists {
				return SectionEditPlan{}, fmt.Errorf("cannot lock absent path %q", edit.Path)
			}
			locks[edit.Path] = LockLocked
			hasUpdate = true
		case EditUnlock:
			if !exists {
				return SectionEditPlan{}, fmt.Errorf("cannot unlock absent path %q", edit.Path)
			}
			locks[edit.Path] = LockUnlocked
			hasUpdate = true
		default:
			return SectionEditPlan{}, fmt.Errorf("unsupported settings edit op %q", edit.Op)
		}
	}

	method := MethodSsUpdate
	switch {
	case hasNew:
		method = MethodSsReplace
	case hasDelete && !hasUpdate:
		method = MethodSsDelete
	}
	return SectionEditPlan{
		Section:           section,
		Updated:           updated,
		Locks:             locks,
		RecommendedMethod: method,
	}, nil
}

// ExecuteSectionEdit runs Read -> ApplySectionEdits -> Write -> ApplyAsync/Apply
// and guarantees Release is called on every exit path.
func ExecuteSectionEdit(ctx context.Context, ops SettingsOps, section string, edits []SettingEdit, cataloguedNew map[string]bool) (revision string, retErr error) {
	if ops.Read == nil || ops.Write == nil || ops.Release == nil {
		return "", errors.New("kscapi: incomplete settings operations")
	}
	defer func() {
		relErr := ops.Release(context.WithoutCancel(ctx))
		if retErr == nil && relErr != nil {
			retErr = relErr
		}
	}()
	current, parentLocks, err := ops.Read(ctx, section)
	if err != nil {
		return "", err
	}
	plan, err := ApplySectionEdits(section, current, parentLocks, edits, cataloguedNew)
	if err != nil {
		return "", err
	}
	if err := ops.Write(ctx, plan.RecommendedMethod, section, plan.Updated, plan.Locks); err != nil {
		return "", err
	}
	if ops.ApplyAsync != nil {
		return ops.ApplyAsync(ctx)
	}
	if ops.Apply != nil {
		return "", ops.Apply(ctx)
	}
	return "", errors.New("kscapi: no apply method configured")
}

func walkParent(root map[string]any, tokens []string) (map[string]any, string, error) {
	cur := root
	for _, tok := range tokens[:len(tokens)-1] {
		next, ok := cur[tok].(map[string]any)
		if !ok {
			return nil, "", fmt.Errorf("missing parent container for %q", tok)
		}
		cur = next
	}
	return cur, tokens[len(tokens)-1], nil
}

func concatArray(existing any, path string) (map[string]any, []any, error) {
	container, ok := existing.(map[string]any)
	if !ok || container[AttrConcatArray] != true {
		return nil, nil, fmt.Errorf("path %q is not a %s concat array", path, AttrConcatArray)
	}
	items, ok := container["items"].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("path %q concat array is missing items slice", path)
	}
	return container, items, nil
}

func compatibleType(existing, proposed any) bool {
	if existing == nil || proposed == nil {
		return false
	}
	return reflect.TypeOf(existing).Kind() == reflect.TypeOf(proposed).Kind()
}

func deepCloneMap(src map[string]any) (map[string]any, error) {
	raw, err := json.Marshal(src)
	if err != nil {
		return nil, err
	}
	var dst map[string]any
	if err := json.Unmarshal(raw, &dst); err != nil {
		return nil, err
	}
	if dst == nil {
		dst = make(map[string]any)
	}
	return dst, nil
}
