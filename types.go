// Package redchamber provides the types of the RedChamber World API client for Go.
package redchamber

import (
	"time"
)

// PublicAsset An asset in the owner's library (metadata only — never a fetchable file URL).
type PublicAsset struct {
	Id          string     `json:"id"`
	Name        *string    `json:"name,omitempty"`
	AssetType   string     `json:"asset_type"`
	ContentType *string    `json:"content_type,omitempty"`
	SizeBytes   int64      `json:"size_bytes"`
	License     *string    `json:"license,omitempty"`
	Source      string     `json:"source"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
}

// PublicAssetList PublicAssetList
type PublicAssetList struct {
	Assets []*PublicAsset `json:"assets"`
	Total  int64          `json:"total"`
}

// PublicListing One of the owner's creator listings in the store, at any moderation state.
type PublicListing struct {
	Id               string   `json:"id"`
	Slug             string   `json:"slug"`
	Name             string   `json:"name"`
	ProductType      *string  `json:"product_type,omitempty"`
	PetalPrice       *int64   `json:"petal_price,omitempty"`
	License          *string  `json:"license,omitempty"`
	ModerationStatus *string  `json:"moderation_status,omitempty"`
	UnpublishReason  *string  `json:"unpublish_reason,omitempty"`
	HeldBy           []string `json:"held_by,omitempty"`
	IsActive         bool     `json:"is_active"`
	IsPurchasable    bool     `json:"is_purchasable"`
	SoldCount        int64    `json:"sold_count"`
}

// PublicListingList PublicListingList
type PublicListingList struct {
	Listings []*PublicListing `json:"listings"`
	Total    int64            `json:"total"`
	Page     int64            `json:"page"`
	Limit    int64            `json:"limit"`
	HasMore  bool             `json:"has_more"`
}

// PublicSale A sale of one of the owner's listings that stands — a delivered order not taken back with
// its money reversed. The creator's USD share of a sale is shown in the creator's payouts, not
// in this answer.
type PublicSale struct {
	OrderId string    `json:"order_id"`
	ItemId  string    `json:"item_id"`
	SoldAt  time.Time `json:"sold_at"`
}

// PublicSaleList PublicSaleList
type PublicSaleList struct {
	Sales     []*PublicSale `json:"sales"`
	NextAfter *string       `json:"next_after,omitempty"`
}

// PublicWorld A world (the owner's view for their own worlds; the public view in search).
type PublicWorld struct {
	Id           string    `json:"id"`
	OwnerId      string    `json:"owner_id"`
	Name         string    `json:"name"`
	Description  *string   `json:"description,omitempty"`
	WorldType    string    `json:"world_type"`
	Visibility   string    `json:"visibility"`
	Tags         []string  `json:"tags"`
	ThumbnailUrl *string   `json:"thumbnail_url,omitempty"`
	IsPublished  bool      `json:"is_published"`
	Status       string    `json:"status"`
	ViewCount    int64     `json:"view_count"`
	LikeCount    int64     `json:"like_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PublicWorldList PublicWorldList
type PublicWorldList struct {
	Worlds []*PublicWorld `json:"worlds"`
	Total  int64          `json:"total"`
	Skip   int64          `json:"skip"`
	Limit  int64          `json:"limit"`
}
