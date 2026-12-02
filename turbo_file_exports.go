package goztl

import (
	"context"
	"fmt"
	"net/http"
)

const tfeBasePath = "turbo/file_exports/"

// TurboFileExportsService is an interface for interfacing with the Turbo file exports
// endpoints of the Zentral API
type TurboFileExportsService interface {
	List(context.Context, *ListOptions) ([]TurboFileExport, *Response, error)
	GetByID(context.Context, string) (*TurboFileExport, *Response, error)
	GetByName(context.Context, string) (*TurboFileExport, *Response, error)
	Create(context.Context, *TurboFileExportRequest) (*TurboFileExport, *Response, error)
	Update(context.Context, string, *TurboFileExportRequest) (*TurboFileExport, *Response, error)
	Delete(context.Context, string) (*Response, error)
}

// TurboFileExportsServiceOp handles communication with the Turbo file exports related
// methods of the Zentral API.
type TurboFileExportsServiceOp struct {
	client *Client
}

var _ TurboFileExportsService = &TurboFileExportsServiceOp{}

// TurboFileExport represents a Zentral Turbo file export
type TurboFileExport struct {
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Patterns    []string  `json:"patterns"`
	MaxSize     int       `json:"max_size"`
	Version     int       `json:"version"`
	JobID       string    `json:"job_id"`
	Created     Timestamp `json:"created_at,omitempty"`
	Updated     Timestamp `json:"updated_at,omitempty"`
}

func (tfe TurboFileExport) String() string {
	return Stringify(tfe)
}

// TurboFileExportRequest represents a request to create or update a Turbo file export
type TurboFileExportRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Patterns    []string `json:"patterns"`
	MaxSize     *int     `json:"max_size,omitempty"`
}

type listTFEOptions struct {
	Name string `url:"name,omitempty"`
}

// List lists all the Turbo file exports.
func (s *TurboFileExportsServiceOp) List(ctx context.Context, opt *ListOptions) ([]TurboFileExport, *Response, error) {
	return s.list(ctx, opt, nil)
}

// GetByID retrieves a Turbo file export by id.
func (s *TurboFileExportsServiceOp) GetByID(ctx context.Context, tfeID string) (*TurboFileExport, *Response, error) {
	if len(tfeID) < 1 {
		return nil, nil, NewArgError("tfeID", "cannot be blank")
	}

	path := fmt.Sprintf("%s%s/", tfeBasePath, tfeID)

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}

	tfe := new(TurboFileExport)

	resp, err := s.client.Do(ctx, req, tfe)
	if err != nil {
		return nil, resp, err
	}

	return tfe, resp, err
}

// GetByName retrieves a Turbo file export by name.
func (s *TurboFileExportsServiceOp) GetByName(ctx context.Context, name string) (*TurboFileExport, *Response, error) {
	if len(name) < 1 {
		return nil, nil, NewArgError("name", "cannot be blank")
	}

	listTFEOpt := &listTFEOptions{Name: name}

	tfes, resp, err := s.list(ctx, nil, listTFEOpt)
	if err != nil {
		return nil, resp, err
	}
	if len(tfes) < 1 {
		return nil, resp, nil
	}

	return &tfes[0], resp, err
}

// Create a new Turbo file export.
func (s *TurboFileExportsServiceOp) Create(ctx context.Context, createRequest *TurboFileExportRequest) (*TurboFileExport, *Response, error) {
	if createRequest == nil {
		return nil, nil, NewArgError("createRequest", "cannot be nil")
	}

	req, err := s.client.NewRequest(ctx, http.MethodPost, tfeBasePath, createRequest)
	if err != nil {
		return nil, nil, err
	}

	tfe := new(TurboFileExport)
	resp, err := s.client.Do(ctx, req, tfe)
	if err != nil {
		return nil, resp, err
	}

	return tfe, resp, err
}

// Update a Turbo file export.
func (s *TurboFileExportsServiceOp) Update(ctx context.Context, tfeID string, updateRequest *TurboFileExportRequest) (*TurboFileExport, *Response, error) {
	if len(tfeID) < 1 {
		return nil, nil, NewArgError("tfeID", "cannot be blank")
	}

	if updateRequest == nil {
		return nil, nil, NewArgError("updateRequest", "cannot be nil")
	}

	path := fmt.Sprintf("%s%s/", tfeBasePath, tfeID)

	req, err := s.client.NewRequest(ctx, http.MethodPut, path, updateRequest)
	if err != nil {
		return nil, nil, err
	}

	tfe := new(TurboFileExport)
	resp, err := s.client.Do(ctx, req, tfe)
	if err != nil {
		return nil, resp, err
	}

	return tfe, resp, err
}

// Delete a Turbo file export.
func (s *TurboFileExportsServiceOp) Delete(ctx context.Context, tfeID string) (*Response, error) {
	if len(tfeID) < 1 {
		return nil, NewArgError("tfeID", "cannot be blank")
	}

	path := fmt.Sprintf("%s%s/", tfeBasePath, tfeID)

	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)

	return resp, err
}

// Helper method for listing Turbo file exports
func (s *TurboFileExportsServiceOp) list(ctx context.Context, opt *ListOptions, tfeOpt *listTFEOptions) ([]TurboFileExport, *Response, error) {
	path := tfeBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, nil, err
	}
	path, err = addOptions(path, tfeOpt)
	if err != nil {
		return nil, nil, err
	}

	return resolveAllPages[TurboFileExport](ctx, s.client, path)
}
