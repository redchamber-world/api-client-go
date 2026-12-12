// Package redchamber provides API methods for projects.
package redchamber

import (
	"context"
	"fmt"
	"net/http"
)

// ProjectsAPI provides methods for projects endpoints.
type ProjectsAPI struct {
	client *Client
}

// StartUpload Start an upload of a ZIP file
func (a *ProjectsAPI) StartUpload(ctx context.Context, data PublicUploadStart) (*PublicUpload, error) {
	path := "/api/v1/public/projects/uploads"
	var result PublicUpload
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ImportZip Import an uploaded ZIP file as a new project
func (a *ProjectsAPI) ImportZip(ctx context.Context, data PublicZipImport) (*PublicJobStarted, error) {
	path := "/api/v1/public/projects/imports/zip"
	var result PublicJobStarted
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ImportGithub Import a GitHub repository as a new project
func (a *ProjectsAPI) ImportGithub(ctx context.Context, data PublicGithubImport) (*PublicJobStarted, error) {
	path := "/api/v1/public/projects/imports/github"
	var result PublicJobStarted
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CheckZip Check an uploaded ZIP file before it is imported
func (a *ProjectsAPI) CheckZip(ctx context.Context, data PublicZipImport) (*PublicJobStarted, error) {
	path := "/api/v1/public/projects/checks/zip"
	var result PublicJobStarted
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CheckGithub Check a GitHub repository before it is imported
func (a *ProjectsAPI) CheckGithub(ctx context.Context, data PublicGithubImport) (*PublicJobStarted, error) {
	path := "/api/v1/public/projects/checks/github"
	var result PublicJobStarted
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetJob Read a job
func (a *ProjectsAPI) GetJob(ctx context.Context, jobId string) (*PublicJob, error) {
	path := fmt.Sprintf("/api/v1/public/projects/jobs/%v", jobId)
	var result PublicJob
	if err := a.client.requestInto(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// PullProject Bring GitHub's new changes into a project
func (a *ProjectsAPI) PullProject(ctx context.Context, projectId string) (*PublicJobStarted, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/pull", projectId)
	var result PublicJobStarted
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateFromZip Bring an uploaded ZIP file into a project
func (a *ProjectsAPI) UpdateFromZip(ctx context.Context, projectId string, data PublicZipUpdate) (*PublicJobStarted, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/imports/zip", projectId)
	var result PublicJobStarted
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CheckProject Check a project
func (a *ProjectsAPI) CheckProject(ctx context.Context, projectId string, ref *string) (*PublicCheck, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/check", projectId)
	params := make(map[string]string)
	if ref != nil {
		params["ref"] = fmt.Sprintf("%v", *ref)
	}
	var result PublicCheck
	if err := a.client.requestInto(ctx, http.MethodGet, path, params, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// PublishRelease Publish a release of a project
func (a *ProjectsAPI) PublishRelease(ctx context.Context, projectId string, data PublicPublish) (*PublicPublished, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/releases", projectId)
	var result PublicPublished
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListReleases List a project's releases
func (a *ProjectsAPI) ListReleases(ctx context.Context, projectId string) (*PublicReleaseList, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/releases", projectId)
	var result PublicReleaseList
	if err := a.client.requestInto(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRelease Read a release
func (a *ProjectsAPI) GetRelease(ctx context.Context, projectId string, releaseId string) (*PublicRelease, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/releases/%v", projectId, releaseId)
	var result PublicRelease
	if err := a.client.requestInto(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SubmitRelease Send a release to the review
func (a *ProjectsAPI) SubmitRelease(ctx context.Context, projectId string, releaseId string) (*PublicRelease, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/releases/%v/submit", projectId, releaseId)
	var result PublicRelease
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GoLive Make an approved release go live
func (a *ProjectsAPI) GoLive(ctx context.Context, projectId string, releaseId string) (*PublicRelease, error) {
	path := fmt.Sprintf("/api/v1/public/projects/%v/releases/%v/go-live", projectId, releaseId)
	var result PublicRelease
	if err := a.client.requestInto(ctx, http.MethodPost, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
