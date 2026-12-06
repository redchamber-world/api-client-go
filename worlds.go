// Package redchamber provides API methods for worlds.
package redchamber

import (
	"context"
	"fmt"
	"net/http"
)

// WorldsAPI provides methods for worlds endpoints.
type WorldsAPI struct {
	client *Client
}

// ListWorlds List your worlds
func (a *WorldsAPI) ListWorlds(ctx context.Context, skip *int64, limit *int64) (*PublicWorldList, error) {
	path := "/api/v1/public/worlds"
	params := make(map[string]string)
	if skip != nil {
		params["skip"] = fmt.Sprintf("%v", *skip)
	}
	if limit != nil {
		params["limit"] = fmt.Sprintf("%v", *limit)
	}
	var result PublicWorldList
	if err := a.client.requestInto(ctx, http.MethodGet, path, params, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchWorlds Search public worlds
func (a *WorldsAPI) SearchWorlds(ctx context.Context, q string, skip *int64, limit *int64) (*PublicWorldList, error) {
	path := "/api/v1/public/worlds/search"
	params := make(map[string]string)
	params["q"] = fmt.Sprintf("%v", q)
	if skip != nil {
		params["skip"] = fmt.Sprintf("%v", *skip)
	}
	if limit != nil {
		params["limit"] = fmt.Sprintf("%v", *limit)
	}
	var result PublicWorldList
	if err := a.client.requestInto(ctx, http.MethodGet, path, params, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
