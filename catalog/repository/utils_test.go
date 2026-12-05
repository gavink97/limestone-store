package repository_test

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gavink97/limestone-catalog/repository"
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
			name:  "SKU stays a string",
			query: url.Values{"sku": {"rendang-daging"}},
			expected: bson.M{
				"sku": "rendang-daging",
			},
		},
		{
			name:  "Name stays a string",
			query: url.Values{"name": {"Sambal Goreng Daging"}},
			expected: bson.M{
				"name": "Sambal Goreng Daging",
			},
		},
		{
			name:  "Desc stays a string",
			query: url.Values{"desc": {"level-3"}},
			expected: bson.M{
				"desc": "level-3",
			},
		},
		{
			name:  "Price is converted to int, not string",
			query: url.Values{"price": {"1500"}},
			expected: bson.M{
				"price": 1500,
			},
		},
		{
			name:  "Category stays a string",
			query: url.Values{"category": {"sambal"}},
			expected: bson.M{
				"category": "sambal",
			},
		},
		{
			name:  "IsActive is converted to bool",
			query: url.Values{"is_active": {"true"}},
			expected: bson.M{
				"is_active": true,
			},
		},
		{
			name:  "IsActive accepts 0 as false",
			query: url.Values{"is_active": {"0"}},
			expected: bson.M{
				"is_active": false,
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
			query: url.Values{"created_at": {"1796292000000"}},
			expected: bson.M{
				"created_at": bson.DateTime(1796292000000),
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
			name:  "Attributes map is filtered by its dotted key",
			query: url.Values{"attributes.color": {"red"}},
			expected: bson.M{
				"attributes.color": "red",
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
				"price": {"1500", "2500"},
			},
			expected: bson.M{
				"price": bson.M{"$in": []any{1500, 2500}},
			},
		},
		{
			name: "repeated map-key param becomes $in of strings",
			query: url.Values{
				"attributes.color": {"red", "blue"},
			},
			expected: bson.M{
				"attributes.color": bson.M{"$in": []any{"red", "blue"}},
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
			name:    "bare map name is rejected, filter per key instead",
			query:   url.Values{"attributes": {"red"}},
			wantErr: "unknown query field",
		},
		{
			name:    "fields of other structs are rejected",
			query:   url.Values{"quantity": {"3"}},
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
			query:   url.Values{"price": {"free"}},
			wantErr: "invalid int",
		},
		{
			name:    "malformed bool is rejected",
			query:   url.Values{"is_active": {"maybe"}},
			wantErr: "invalid bool",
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
