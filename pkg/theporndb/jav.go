package theporndb

import (
	"context"
	"net/url"
)

// SearchJAVCandidates returns up to 50 matches in catalog order.
func (c *Client) SearchJAVCandidates(ctx context.Context, query string) ([]SceneResource, error) {
	// The /jav endpoint limits each page to 25 results.
	params := url.Values{"q": {query}, "per_page": {"25"}}
	first, err := c.SearchJAV(ctx, params)
	if err != nil {
		return nil, err
	}
	if first.Meta.LastPage <= 1 {
		return first.Data, nil
	}
	params.Set("page", "2")
	second, err := c.SearchJAV(ctx, params)
	if err != nil {
		return nil, err
	}
	return append(first.Data, second.Data...), nil
}
