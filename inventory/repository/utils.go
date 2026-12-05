package repository

import (
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gavink97/limestone-inventory/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Field table: maps every query/sort key (bson or json tag, dotted for
// nested fields) to its real bson path plus a converter that turns a raw
// query-string value into the Go type the struct actually stores.

type fieldCodec struct {
	path string // canonical bson path, e.g. "items.item_id"
	conv func(string) (any, error)
}

var (
	typeObjectID = reflect.TypeFor[bson.ObjectID]()
	typeDateTime = reflect.TypeFor[bson.DateTime]()
)

var orderFields = buildFieldTable(reflect.TypeFor[types.Stock](), "")

func buildFieldTable(t reflect.Type, prefix string) map[string]fieldCodec {
	table := make(map[string]fieldCodec)

	for f := range t.Fields() {
		if !f.IsExported() {
			continue // mongo-driver ignores unexported fields
		}

		name, _, _ := strings.Cut(f.Tag.Get("bson"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			// no bson tag: the driver falls back to the lowercased Go field
			// name, so the query table must accept that name too
			name = strings.ToLower(f.Name)
		}
		path := prefix + name

		// pointers are transparent: query values compare by value
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}

		if conv := converterFor(ft); conv != nil {
			c := fieldCodec{path: path, conv: conv}
			table[path] = c
			// also accept the json tag name (e.g. "id" -> "_id")
			j, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if j != "" && j != "-" && prefix+j != path {
				table[prefix+j] = c
			}

			continue
		}

		// composite field: recurse into slices of structs (OrderItems)
		// or nested structs, producing dotted paths.
		switch {
		case ft.Kind() == reflect.Slice:
			elem := ft.Elem()
			if elem.Kind() == reflect.Pointer {
				elem = elem.Elem()
			}
			if elem.Kind() == reflect.Struct {
				maps.Copy(table, buildFieldTable(elem, path+"."))
			}
		case ft.Kind() == reflect.Struct:
			maps.Copy(table, buildFieldTable(ft, path+"."))
		}
	}

	return table
}

func converterFor(t reflect.Type) func(string) (any, error) {
	switch {
	case t == typeObjectID: // must come before generic array/int checks
		return convObjectID
	case t == typeDateTime: // must come before generic int64 check
		return convDateTime
	case isIntKind(t.Kind()): // any signed/unsigned int size, not just int/int64
		return convInt
	case t.Kind() == reflect.String:
		return convString
	default:
		return nil // recurse into slices/structs
	}
}

func isIntKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	default:
		return false
	}
}

func convObjectID(s string) (any, error) {
	id, err := bson.ObjectIDFromHex(strings.TrimSpace(s))
	if err != nil {
		return nil, fmt.Errorf("invalid ObjectId %q: %w", s, err)
	}
	return id, nil
}

func convDateTime(s string) (any, error) {
	s = strings.TrimSpace(s)
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil { // unix milliseconds
		return bson.DateTime(ms), nil
	}
	if ts, err := time.Parse(time.RFC3339, s); err == nil { // 2026-12-03T10:00:00Z
		return bson.DateTime(ts.UnixMilli()), nil
	}
	return nil, fmt.Errorf("invalid datetime %q (want unix millis or RFC3339)", s)
}

func convInt(s string) (any, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return nil, fmt.Errorf("invalid int %q: %w", s, err)
	}
	return n, nil
}

func convString(s string) (any, error) { return s, nil }

func ValuesToBson(q url.Values) (bson.M, error) {
	m := make(bson.M, len(q))

	for key, vals := range q {
		codec, ok := orderFields[key]
		if !ok {
			return nil, fmt.Errorf("unknown query field %q", key)
		}

		converted := make([]any, len(vals))
		for i, v := range vals {
			c, err := codec.conv(v)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", key, err)
			}
			converted[i] = c
		}

		if len(converted) == 1 {
			m[codec.path] = converted[0]
		} else {
			m[codec.path] = bson.M{"$in": converted}
		}
	}

	return m, nil
}
