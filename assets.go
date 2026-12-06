// Package redchamber provides API methods for assets.
package redchamber

import (
	"context"
	"net/http"
)

// AssetsAPI provides methods for assets endpoints.
type AssetsAPI struct {
	client *Client
}

// ListAssets List your assets
func (a *AssetsAPI) ListAssets(ctx context.Context) (*PublicAssetList, error) {
	path := "/api/v1/public/assets"
	var result PublicAssetList
	if err := a.client.requestInto(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
