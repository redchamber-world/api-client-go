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

// PublicCheck What a publish of the project would refuse that its files already tell — the rules
// Creator Studio's Check runs. Nothing is changed.
type PublicCheck struct {
	// No finding is an error
	Ok bool `json:"ok"`
	// The project's kind, when it is known
	Kind *string `json:"kind,omitempty"`
	// What runs the project, when it is known
	Runtime *string `json:"runtime,omitempty"`
	// The project's title
	Title string `json:"title"`
	// How many files the project has, when they could be counted
	Files *int64 `json:"files,omitempty"`
	// Their size in bytes, when they could be counted
	SizeBytes *int64 `json:"size_bytes,omitempty"`
	// Every finding, errors first
	Findings []*PublicFinding `json:"findings"`
	// What only a build can tell, a sentence each
	NotChecked []string `json:"not_checked"`
}

// PublicFinding One finding of a check: what a publish would refuse (`error`), or what will not work as
// you expect (`warning`).
type PublicFinding struct {
	// `error` or `warning`
	Level string `json:"level"`
	// The rule's code
	Code string `json:"code"`
	// The file it is about
	Path *string `json:"path,omitempty"`
	// The line of the file it was found on, when it has one
	Line *int64 `json:"line,omitempty"`
	// What it found, in a sentence
	Message string `json:"message"`
	// What it found, as data — a permission's key, an address, names joined by `, ` — when the rule has some
	Detail *string `json:"detail,omitempty"`
}

// PublicGithubImport A GitHub repository, to import as a new project or to check before it is imported. A
// private repository is read with the GitHub account connected in Creator Studio.
type PublicGithubImport struct {
	// The repository's address — a folder's (`…/tree/<branch>/<folder>`) too
	Url string `json:"url"`
	// The branch to read; left out, the one the address names, else the repository's default branch
	Branch *string `json:"branch,omitempty"`
	// The folder that holds the project; left out, the one the address names, else the repository's root
	Subpath *string `json:"subpath,omitempty"`
	// The project's title. Left out, the project is named by the listing title of the repository's `redchamber.json` — or, without one, by the repository's name
	Title *string `json:"title,omitempty"`
}

// PublicImportWarning Something an import could not bring over as it was.
type PublicImportWarning struct {
	// What it was, as a code
	Code string `json:"code"`
	// The file it was about
	Path *string `json:"path,omitempty"`
}

// PublicImportedProject The project an import made.
type PublicImportedProject struct {
	// The project's id
	ProjectId string `json:"project_id"`
	// The project's title
	Title string `json:"title"`
	// How many files the project was made with
	ImportedFiles int64 `json:"imported_files"`
	// The files held no `redchamber.json`, so the platform drafted the project's settings: confirm them once in Creator Studio before the project can be published
	SettingsDrafted bool `json:"settings_drafted"`
	// What could not be brought over
	Warnings []*PublicImportWarning `json:"warnings"`
}

// PublicJob One of your jobs — an import, a check before an import, a pull from GitHub, an update of
// a project from a ZIP file — while it runs and for 24 hours after it ended.
type PublicJob struct {
	// The job's id
	JobId string `json:"job_id"`
	// `import` / `import_check`: an uploaded ZIP file's import / check; `github_import` / `github_check`: a GitHub repository's; `github_pull`: a pull; `update`: an uploaded ZIP file brought into a project
	Kind string `json:"kind"`
	// Where the job is
	State string `json:"state"`
	// The last stage it reached (`downloading`, `importing` …)
	Stage *string `json:"stage,omitempty"`
	// When it started
	StartedAt time.Time `json:"started_at"`
	// When it ended
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	// When an import is `done`: the project it made
	Project *PublicImportedProject `json:"project,omitempty"`
	// When a check is `done`: what it found
	Check *PublicCheck `json:"check,omitempty"`
	// When a pull is `done`: what it brought in
	Pull *PublicPull `json:"pull,omitempty"`
	// When an update is `done`: what it did to the project
	Update *PublicUpdate `json:"update,omitempty"`
	// When the job `failed`: why
	Error *PublicJobError `json:"error,omitempty"`
}

// PublicJobError Why a job failed: its own code, the sentence Creator Studio shows a creator for it, and —
// when another job of yours was running — which one.
type PublicJobError struct {
	// The failure's own code (`job_running`, `upload_incomplete`, `repo_not_found`, `too_large`, `merge_conflict`, `link_changed` …)
	Code string `json:"code"`
	// The failure, in the sentence Creator Studio shows a creator
	Message string `json:"message"`
	// With `job_running`: the id of the import, check or update of yours that is running, to read with `get_job`. Null when no job is named: one started in Creator Studio has no id, the `job_running` of a pull, or of an update that met another job of its project, names none, and neither does one whose running job the platform could not read
	RunningJobId *string `json:"running_job_id,omitempty"`
}

// PublicJobStarted A job, started: read it by its id until it is `done` or `failed`.
type PublicJobStarted struct {
	// The job's id
	JobId string `json:"job_id"`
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

// PublicPublish A release of the project to publish, with your declaration. Its kind, listing and
// permissions are the ones the project's `redchamber.json` holds, and its name the listing's
// title — or, when that title is blank, the project's own name; its description and tags are
// the project's own, set in its settings in Creator Studio; what it sells is the one its
// `redchamber.plan.json` holds.
type PublicPublish struct {
	// Which part of the latest version the release raises
	VersionBump *string `json:"version_bump,omitempty"`
	// The release's notes for its players
	Notes *string `json:"notes,omitempty"`
	// Who can see the creation
	Visibility *string `json:"visibility,omitempty"`
	// The page that lists the creation, when it is not its kind's own; left out, the one `redchamber.json` names
	Destination *string `json:"destination,omitempty"`
	// Once approved, the release waits `ready` for your go-live; false: it goes live as soon as it is approved
	PreviewBeforeGoingLive *bool `json:"preview_before_going_live,omitempty"`
	// Once built, the release waits `built` for you to send it to the review; false: it goes to the review as soon as it is built
	HoldBeforeReview *bool `json:"hold_before_review,omitempty"`
	// You own, or are licensed to use, everything in the creation. Must be true
	OwnsRights bool `json:"owns_rights"`
	// The listing (its kind, its maturity, its descriptors) describes the creation truly. Must be true
	LabelTruthful bool `json:"label_truthful"`
	// The creation sells nothing through a checkout off the platform. Must be true
	NoOffplatformCheckout bool `json:"no_offplatform_checkout"`
	// The permissions in `redchamber.json` are the ones the creation uses. Must be true
	PermissionsMatch bool `json:"permissions_match"`
}

// PublicPublished The release a publish made, and its state: `building` while it is built; then it is
// reviewed, and once approved it goes live — or waits `ready` for your go-live.
type PublicPublished struct {
	// The release's id
	ReleaseId string `json:"release_id"`
	// The release's version
	Version string `json:"version"`
	// The release's state
	State string `json:"state"`
	// The creation's id: the world it is published as
	WorldId *string `json:"world_id,omitempty"`
	// The creation's page
	Url *string `json:"url,omitempty"`
}

// PublicPull What a pull brought in from GitHub.
type PublicPull struct {
	// `merged`: GitHub's new changes are in the project; `up_to_date`: there were none
	Status string `json:"status"`
	// The GitHub commit the project now holds
	GithubCommit string `json:"github_commit"`
}

// PublicRelease One release of a project.
type PublicRelease struct {
	// The release's id
	Id string `json:"id"`
	// The project's id
	ProjectId string `json:"project_id"`
	// The release's version
	Version string `json:"version"`
	// The release's state
	State string `json:"state"`
	// The creation's kind, as `redchamber.json` says it (`game` …)
	Kind string `json:"kind"`
	// What runs it (`web`, `godot` …)
	Runtime string `json:"runtime"`
	// The page that lists it
	Destination string `json:"destination"`
	// Its notes
	Notes *string `json:"notes,omitempty"`
	// Once approved, it waits `ready` for a go-live
	PreviewBeforeGoingLive bool `json:"preview_before_going_live"`
	// Once built, it waits `built` to be sent
	HoldBeforeReview bool `json:"hold_before_review"`
	// Why it failed: a code (`scan_rejected`, `build_rejected` …), and the refusal's words after it when there are some
	BuildError *string `json:"build_error,omitempty"`
	// The scan of its files — why a release `scan_rejected` was refused; none before its files were scanned
	Scan *PublicScan `json:"scan,omitempty"`
	// What its review decided
	ReviewResult *string `json:"review_result,omitempty"`
	// What the reviewer wrote
	ReviewNotes *string `json:"review_notes,omitempty"`
	// In `review`: its place in the queue (1 is next)
	ReviewQueuePosition *int64 `json:"review_queue_position,omitempty"`
	// In `review`: how many releases the queue holds
	ReviewQueueTotal *int64 `json:"review_queue_total,omitempty"`
	// When it was made
	CreatedAt time.Time `json:"created_at"`
	// When it last changed
	UpdatedAt time.Time `json:"updated_at"`
	// When it went live
	PublishedAt *time.Time `json:"published_at,omitempty"`
	// When it stopped being played
	RetiredAt *time.Time `json:"retired_at,omitempty"`
}

// PublicReleaseList A project's releases, newest first, and the one that is live.
type PublicReleaseList struct {
	// The newest releases
	Releases []*PublicRelease `json:"releases"`
	// How many releases the project has
	Total int64 `json:"total"`
	// The release players play now; none while none is live
	LiveReleaseId *string `json:"live_release_id,omitempty"`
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

// PublicScan The scan of a release's files, before it is released.
type PublicScan struct {
	// `rejected` when a finding refuses the release, `warnings` when one warns, else `clean`
	Verdict string `json:"verdict"`
	// Every finding
	Findings []*PublicScanFinding `json:"findings"`
}

// PublicScanFinding One thing the scan of a release's files found.
type PublicScanFinding struct {
	// The rule that found it (`malware`, `phishing_form` …)
	Rule string `json:"rule"`
	// `reject`: it refuses the release; `warn`: the reviewer reads it
	Severity string `json:"severity"`
	// The file
	Path string `json:"path"`
	// The line of its first occurrence, in a text file
	Line *int64 `json:"line,omitempty"`
	// What was found, in plain words
	Detail string `json:"detail"`
}

// PublicUpdate What an update brought into the project from a ZIP file.
type PublicUpdate struct {
	// `merged`: the file's changes are in the project; `up_to_date`: the project already held what the file brings; `replaced`: the project's files are the file's
	Status string `json:"status"`
	// With `replaced`: the branch that keeps the project as it was before
	BackupBranch *string `json:"backup_branch,omitempty"`
	// The file held no `redchamber.json` and replaced the project's files, so the platform drafted the project's settings again: confirm them once in Creator Studio before the project can be published
	SettingsDrafted bool `json:"settings_drafted"`
}

// PublicUpload An upload of a ZIP file, started. PUT each part of the file to its address — part `n` is
// the file's bytes from `(n - 1) × part_size`, `part_size` of them or the rest — within an hour,
// and keep the `ETag` header each PUT answers. Then hand `upload_id`, `multipart_upload_id` and
// every part's number and `ETag` to an import or a check of the file, or to an update of a
// project from it.
type PublicUpload struct {
	// The upload's id
	UploadId string `json:"upload_id"`
	// The id of the upload's parts
	MultipartUploadId string `json:"multipart_upload_id"`
	// The size of every part but the last, in bytes
	PartSize int64 `json:"part_size"`
	// Every part of the file, in order
	Parts []*PublicUploadPart `json:"parts"`
}

// PublicUploadPart One part of an upload: PUT the part's bytes to its address.
type PublicUploadPart struct {
	// The part's number, from 1
	PartNumber int64 `json:"part_number"`
	// Where to PUT the part's bytes: a signed address of the platform's storage that takes this part, for an hour from the upload's start. It names the file the upload becomes; nothing else of the storage is given
	Url string `json:"url"`
}

// PublicUploadStart The ZIP file you are about to upload.
type PublicUploadStart struct {
	// The ZIP file's size, in bytes
	Size int64 `json:"size"`
	// The project the file will update (`update_from_zip`): the file's size is then held to the plan of that project's owner, and your role in the project must let you change it. Left out for a file to import or check as a new project (`import_zip`, `check_zip`): the size is held to your plan
	ProjectId *string `json:"project_id,omitempty"`
}

// PublicUploadedPart A part of the ZIP file, uploaded.
type PublicUploadedPart struct {
	// The part's number
	PartNumber int64 `json:"part_number"`
	// The `ETag` header its PUT answered, as it was answered
	Etag string `json:"etag"`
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

// PublicZipImport An uploaded ZIP file, to import as a new project or to check before it is imported.
type PublicZipImport struct {
	// The upload's id
	UploadId string `json:"upload_id"`
	// The id of the upload's parts
	MultipartUploadId string `json:"multipart_upload_id"`
	// Every part uploaded
	Parts []*PublicUploadedPart `json:"parts"`
	// The project's title. Left out, the project is named by the listing title of the `redchamber.json` the file holds — or, without one, a default title
	Title *string `json:"title,omitempty"`
}

// PublicZipUpdate An uploaded ZIP file, to bring into a project as a new version of its files.
type PublicZipUpdate struct {
	// The upload's id
	UploadId string `json:"upload_id"`
	// The id of the upload's parts
	MultipartUploadId string `json:"multipart_upload_id"`
	// Every part uploaded
	Parts []*PublicUploadedPart `json:"parts"`
	// `merge`: the changes the file makes to the ZIP file brought into the project before it are merged into the project, and what was changed in Creator Studio is kept — a project no ZIP file was brought into before can only be replaced (`no_earlier_copy`); `replace`: the project's files become the file's, and the project as it was is kept on a backup branch. Left out, `merge`
	Mode *string `json:"mode,omitempty"`
}
