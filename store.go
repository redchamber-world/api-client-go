// Package redchamber provides API methods for store.
package redchamber

import (
	"context"
	"fmt"
	"net/http"
)

// StoreAPI provides methods for store endpoints.
type StoreAPI struct {
	client *Client
}

// ListListings List your store listings
func (a *StoreAPI) ListListings(ctx context.Context, page *int64, limit *int64) (*PublicListingList, error) {
	path := "/api/v1/public/store/listings"
	params := make(map[string]string)
	if page != nil {
		params["page"] = fmt.Sprintf("%v", *page)
	}
	if limit != nil {
		params["limit"] = fmt.Sprintf("%v", *limit)
	}
	var result PublicListingList
	if err := a.client.requestInto(ctx, http.MethodGet, path, params, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListSales List your store sales
func (a *StoreAPI) ListSales(ctx context.Context, limit *int64, after *string) (*PublicSaleList, error) {
	path := "/api/v1/public/store/sales"
	params := make(map[string]string)
	if limit != nil {
		params["limit"] = fmt.Sprintf("%v", *limit)
	}
	if after != nil {
		params["after"] = fmt.Sprintf("%v", *after)
	}
	var result PublicSaleList
	if err := a.client.requestInto(ctx, http.MethodGet, path, params, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
