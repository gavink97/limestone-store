package repository_test

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gavink97/limestone-checkout/repository"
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
			name:  "Items is matched through its nested fields: ItemID",
			query: url.Values{"items.item_id": {"6735f1e6f7c2f6a3d4e5b6a9"}},
			expected: bson.M{
				"items.item_id": oid(t, "6735f1e6f7c2f6a3d4e5b6a9"),
			},
		},
		{
			name:  "Items nested field SKU stays a string",
			query: url.Values{"items.sku": {"rendang-daging"}},
			expected: bson.M{
				"items.sku": "rendang-daging",
			},
		},
		{
			name:  "Items nested field Price is converted to int",
			query: url.Values{"items.price": {"1500"}},
			expected: bson.M{
				"items.price": 1500,
			},
		},
		{
			name:  "Items nested field Quantity is converted to int",
			query: url.Values{"items.quantity": {"3"}},
			expected: bson.M{
				"items.quantity": 3,
			},
		},
		{
			name:  "Total is converted to int, not string",
			query: url.Values{"total": {"2500"}},
			expected: bson.M{
				"total": 2500,
			},
		},
		{
			name:  "Status stays a string",
			query: url.Values{"status": {"shipped"}},
			expected: bson.M{
				"status": "shipped",
			},
		},
		{
			name:  "CreatedAt accepts RFC3339 and becomes bson.DateTime",
			query: url.Values{"created_at": {"2026-12-03T10:00:00Z"}},
			expected: bson.M{
				"created_at": bson.DateTime(time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC).UnixMilli()),
			},
		},
		{
			name:  "CreatedAt accepts unix milliseconds",
			query: url.Values{"created_at": {"1764756000000"}},
			expected: bson.M{
				"created_at": bson.DateTime(1764756000000),
			},
		},
		{
			name:  "CreatedAt is also reachable via its json tag",
			query: url.Values{"create_at": {"2026-12-03T10:00:00Z"}},
			expected: bson.M{
				"created_at": bson.DateTime(time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC).UnixMilli()),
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
			name: "repeated numeric param becomes $in of ints",
			query: url.Values{
				"items.price": {"1500", "2500"},
			},
			expected: bson.M{
				"items.price": bson.M{"$in": []any{1500, 2500}},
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
			name:    "malformed ObjectId is rejected",
			query:   url.Values{"id": {"not-hex"}},
			wantErr: "invalid ObjectId",
		},
		{
			name:    "malformed datetime is rejected",
			query:   url.Values{"created_at": {"yesterday"}},
			wantErr: "invalid datetime",
		},
		{
			name:    "malformed int is rejected",
			query:   url.Values{"total": {"free"}},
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
