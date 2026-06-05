package receipt

import (
	"strings"
	"time"
)

// ReceiptFilter defines criteria for filtering receipts
type ReceiptFilter struct {
	StartDate    *time.Time
	EndDate      *time.Time
	MinAmount    *int
	MaxAmount    *int
	Title        string
	IsReimbursed *bool
}

// SearchReceipts returns receipts matching the filter criteria
func (s *Service) SearchReceipts(filter ReceiptFilter) ([]*Receipt, error) {
	receipts, err := s.ListReceipts()
	if err != nil {
		return nil, err
	}

	var filtered []*Receipt
	for _, r := range receipts {
		if filter.StartDate != nil && r.Date.Before(*filter.StartDate) {
			continue
		}
		if filter.EndDate != nil && r.Date.After(*filter.EndDate) {
			continue
		}
		if filter.MinAmount != nil && r.Amount < *filter.MinAmount {
			continue
		}
		if filter.MaxAmount != nil && r.Amount > *filter.MaxAmount {
			continue
		}
		if filter.Title != "" && !strings.Contains(strings.ToLower(r.Title), strings.ToLower(filter.Title)) {
			continue
		}
		if filter.IsReimbursed != nil {
			isReimbursed := r.ReimbursementID != ""
			if *filter.IsReimbursed != isReimbursed {
				continue
			}
		}
		filtered = append(filtered, r)
	}

	return filtered, nil
}
