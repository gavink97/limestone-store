package repository_test

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gavink97/limestone-inventory/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func oid(t *testing.T, hex string) bson.ObjectID {
	t.Helper()
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		t.Fatalf("invalid test fixture ObjectId %q: %v", hex, err)
	}
	return id
}

func TestValuesToBson(t *testing.T) {
	tests := []struct {
		name     string
		query    url.Values
		expected bson.M
		wantErr  string
	}{
		{
			name:     "ID by json tag name maps to _id",
			query:    url.Values{"id": {"6735f1e6f7c2f6a3d4e5b6a7"}},
			expected: bson.M{"_id": oid(t, "6735f1e6f7c2f6a3d4e5b6a7")},
		},
		{
			name:     "ID by bson field name also accepted",
			query:    url.Values{"_id": {"6735f1e6f7c2f6a3d4e5b6a7"}},
			expected: bson.M{"_id": oid(t, "6735f1e6f7c2f6a3d4e5b6a7")},
		},
		{
			name:  "ItemID is converted to an ObjectID",
			query: url.Values{"item_id": {"6735f1e6f7c2f6a3d4e5b6a9"}},
			expected: bson.M{
				"item_id": oid(t, "6735f1e6f7c2f6a3d4e5b6a9"),
			},
		},
		{
			name:  "SKU stays a string",
			query: url.Values{"sku": {"rendang-daging"}},
			expected: bson.M{
				"sku": "rendang-daging",
			},
		},
		{
			name:  "Quantity is converted to int through its pointer field",
			query: url.Values{"quantity": {"3"}},
			expected: bson.M{
				"quantity": 3,
			},
		},
		{
			name:  "QuantityReserved is converted to int through its pointer field",
			query: url.Values{"quantity_reserved": {"12"}},
			expected: bson.M{
				"quantity_reserved": 12,
			},
		},
		{
			name:  "LastUpdated accepts RFC3339 and becomes bson.DateTime",
			query: url.Values{"last_updated": {"2026-12-04T08:30:00Z"}},
			expected: bson.M{
				"last_updated": bson.DateTime(time.Date(2026, 12, 4, 8, 30, 0, 0, time.UTC).UnixMilli()),
			},
		},
		{
			name:  "LastUpdated accepts unix milliseconds",
			query: url.Values{"last_updated": {"1796373000000"}},
			expected: bson.M{
				"last_updated": bson.DateTime(1796373000000),
			},
		},

		{
			name: "repeated id param becomes $in of ObjectIDs",
			query: url.Values{
				"id": {"6735f1e6f7c2f6a3d4e5b6a7", "6735f1e6f7c2f6a3d4e5b6a8"},
			},
			expected: bson.M{
				"_id": bson.M{"$in": []any{
					oid(t, "6735f1e6f7c2f6a3d4e5b6a7"),
					oid(t, "6735f1e6f7c2f6a3d4e5b6a8"),
				}},
			},
		},
		{
			name: "repeated quantity param becomes $in of ints",
			query: url.Values{
				"quantity": {"3", "12"},
			},
			expected: bson.M{
				"quantity": bson.M{"$in": []any{3, 12}},
			},
		},
		{
			name:     "empty query yields empty filter",
			query:    url.Values{},
			expected: bson.M{},
		},

		{
			name:    "unknown field is rejected",
			query:   url.Values{"bogus": {"1"}},
			wantErr: "unknown query field",
		},
		{
			name:    "nested items paths from the old struct are rejected",
			query:   url.Values{"items.sku": {"rendang-daging"}},
			wantErr: "unknown query field",
		},
		{
			name:    "malformed ObjectId is rejected",
			query:   url.Values{"id": {"not-hex"}},
			wantErr: "invalid ObjectId",
		},
		{
			name:    "malformed datetime is rejected",
			query:   url.Values{"last_updated": {"yesterday"}},
			wantErr: "invalid datetime",
		},
		{
			name:    "malformed int is rejected",
			query:   url.Values{"quantity": {"free"}},
			wantErr: "invalid int",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repository.ValuesToBson(tt.query)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got result %v", tt.wantErr, got)
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got: %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(tt.expected, got) {
				t.Errorf("mismatch\nexpected: %v\nreceived: %v", tt.expected, got)
			}
		})
	}
}
