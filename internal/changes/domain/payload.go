package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func JSONFields(t reflect.Type) map[string]reflect.Type {
	fields := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		if name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			fields[name] = t.Field(i).Type
		}
	}
	return fields
}

func Canonical(raw []byte, known map[string]reflect.Type) (json.RawMessage, error) {
	invalid := apperr.NewValidationError("invalid JSON body", nil)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, invalid
	}
	for name, value := range fields {
		fieldType, ok := known[name]
		if !ok {
			delete(fields, name)
			continue
		}
		typed := reflect.New(fieldType)
		if err := json.Unmarshal(value, typed.Interface()); err != nil {
			return nil, invalid
		}
		canonical, err := json.Marshal(typed.Elem().Interface())
		if err != nil {
			return nil, err
		}
		fields[name] = canonical
	}
	return json.Marshal(fields)
}

func CanonicalRequest(action Action, raw []byte, create, update map[string]reflect.Type, clearable ...string) (json.RawMessage, error) {
	switch action {
	case ActionCreate:
		return withoutNullPointers(raw, create)
	case ActionUpdate:
		return withoutNullPointers(raw, update, clearable...)
	default:
		return nil, nil
	}
}

func withoutNullPointers(raw []byte, known map[string]reflect.Type, keep ...string) (json.RawMessage, error) {
	out, err := Canonical(raw, known)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(out, &fields); err != nil {
		return nil, err
	}
	for name, value := range fields {
		if string(value) == "null" && known[name].Kind() == reflect.Pointer && !slices.Contains(keep, name) {
			delete(fields, name)
		}
	}
	return json.Marshal(fields)
}

func IsNull(payload json.RawMessage, name string) bool {
	var fields map[string]json.RawMessage
	return json.Unmarshal(payload, &fields) == nil && string(fields[name]) == "null"
}

func BlankNulls(payload json.RawMessage, names ...string) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		return nil, err
	}
	for _, name := range names {
		if string(fields[name]) == "null" {
			fields[name] = json.RawMessage(`""`)
		}
	}
	return json.Marshal(fields)
}

func Complete(payload json.RawMessage, known map[string]reflect.Type) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		return nil, err
	}
	for name, fieldType := range known {
		if _, ok := fields[name]; ok {
			continue
		}
		zero, err := json.Marshal(reflect.Zero(fieldType).Interface())
		if err != nil {
			return nil, err
		}
		fields[name] = zero
	}
	return json.Marshal(fields)
}

func Decode(payload json.RawMessage, into any) error {
	if err := json.Unmarshal(payload, into); err != nil {
		return apperr.NewValidationError("dữ liệu yêu cầu sai định dạng", nil)
	}
	return nil
}

func Encode(title string, data any) (*Snapshot, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return &Snapshot{Title: title, Data: raw}, nil
}

func DropNulls(payload json.RawMessage, names ...string) (json.RawMessage, error) {
	if len(payload) == 0 {
		return payload, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		return nil, err
	}
	for _, name := range names {
		if string(fields[name]) == "null" {
			delete(fields, name)
		}
	}
	return json.Marshal(fields)
}

func Overlay(current any, payload json.RawMessage, into any) error {
	raw, err := json.Marshal(current)
	if err != nil {
		return err
	}
	var merged, sent map[string]json.RawMessage
	if err := json.Unmarshal(raw, &merged); err != nil {
		return err
	}
	for name, value := range merged {
		if string(value) == "null" {
			delete(merged, name)
		}
	}
	if err := Decode(payload, &sent); err != nil {
		return err
	}
	maps.Copy(merged, sent)
	out, err := json.Marshal(merged)
	if err != nil {
		return err
	}
	return Decode(out, into)
}

func Digest(data json.RawMessage) (string, error) {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return "", err
	}
	sorted, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(sorted)
	return hex.EncodeToString(sum[:]), nil
}
