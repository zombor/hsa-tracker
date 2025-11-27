package receipt

import (
	"testing"
	"time"
)

func TestSearchReceipts(t *testing.T) {
	// Setup test data
	now := time.Now()
	receipts := []*Receipt{
		{
			ID:              "1",
			Title:           "Coffee Shop",
			Date:            now.Add(-24 * time.Hour),
			Amount:          550, // $5.50
			ReimbursementID: "",
		},
		{
			ID:              "2",
			Title:           "Office Supplies",
			Date:            now.Add(-48 * time.Hour),
			Amount:          12000, // $120.00
			ReimbursementID: "reimb-1",
		},
		{
			ID:              "3",
			Title:           "Taxi Ride",
			Date:            now.Add(-72 * time.Hour),
			Amount:          3500, // $35.00
			ReimbursementID: "",
		},
	}

	// Create a mock DB that returns these receipts
	db := newMockDB()
	for _, r := range receipts {
		db.receipts[r.ID] = r
	}

	service := NewService(db, newMockScanner(), newMockStorage())

	tests := []struct {
		name          string
		filter        ReceiptFilter
		expectedCount int
		verify        func([]*Receipt) bool
	}{
		{
			name:          "No filter",
			filter:        ReceiptFilter{},
			expectedCount: 3,
		},
		{
			name: "Filter by title (case insensitive)",
			filter: ReceiptFilter{
				Title: "coffee",
			},
			expectedCount: 1,
			verify: func(rs []*Receipt) bool {
				return rs[0].Title == "Coffee Shop"
			},
		},
		{
			name: "Filter by min amount",
			filter: ReceiptFilter{
				MinAmount: intPtr(3000), // $30.00
			},
			expectedCount: 2,
		},
		{
			name: "Filter by max amount",
			filter: ReceiptFilter{
				MaxAmount: intPtr(1000), // $10.00
			},
			expectedCount: 1,
		},
		{
			name: "Filter by date range",
			filter: ReceiptFilter{
				StartDate: timePtr(now.Add(-50 * time.Hour)),
				EndDate:   timePtr(now.Add(-10 * time.Hour)),
			},
			expectedCount: 2, // Coffee Shop and Office Supplies
		},
		{
			name: "Filter by reimbursed status (true)",
			filter: ReceiptFilter{
				IsReimbursed: boolPtr(true),
			},
			expectedCount: 1,
			verify: func(rs []*Receipt) bool {
				return rs[0].ID == "2"
			},
		},
		{
			name: "Filter by reimbursed status (false)",
			filter: ReceiptFilter{
				IsReimbursed: boolPtr(false),
			},
			expectedCount: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			results, err := service.SearchReceipts(tc.filter)
			if err != nil {
				t.Fatalf("SearchReceipts failed: %v", err)
			}
			if len(results) != tc.expectedCount {
				t.Errorf("Expected %d receipts, got %d", tc.expectedCount, len(results))
			}
			if tc.verify != nil && len(results) > 0 {
				if !tc.verify(results) {
					t.Errorf("Verification failed for test case: %s", tc.name)
				}
			}
		})
	}
}

func intPtr(i int) *int {
	return &i
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func boolPtr(b bool) *bool {
	return &b
}
