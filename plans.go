package nozle

import (
	"context"
	"fmt"
)

const (
	plansPerPage = 100
	maxPlanPages = 100
)

// Plans returns every plan in the catalog, following meta.next_page across pages.
func (c *Client) Plans(ctx context.Context) ([]Plan, error) {
	var plans []Plan
	page := 1
	for i := 0; i < maxPlanPages; i++ {
		var out struct {
			Plans []Plan `json:"plans"`
			Meta  struct {
				NextPage *int `json:"next_page"`
			} `json:"meta"`
		}
		path := fmt.Sprintf("/api/v1/plans?page=%d&per_page=%d", page, plansPerPage)
		if err := c.request(ctx, "plans", "GET", false, path, nil, &out, ""); err != nil {
			return nil, err
		}
		plans = append(plans, out.Plans...)
		// A next_page that does not advance would loop forever.
		if out.Meta.NextPage == nil || *out.Meta.NextPage <= page {
			return plans, nil
		}
		page = *out.Meta.NextPage
	}
	return nil, fmt.Errorf("plans: more than %d pages", maxPlanPages)
}
