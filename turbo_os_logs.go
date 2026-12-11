package goztl

import (
	"context"
	"fmt"
	"net/http"
)

const tolBasePath = "turbo/os_logs/"

// TurboOSLogsService is an interface for interfacing with the Turbo OS logs
// endpoints of the Zentral API
type TurboOSLogsService interface {
	List(context.Context, *ListOptions) ([]TurboOSLog, *Response, error)
	GetByID(context.Context, string) (*TurboOSLog, *Response, error)
	GetByName(context.Context, string) (*TurboOSLog, *Response, error)
	Create(context.Context, *TurboOSLogRequest) (*TurboOSLog, *Response, error)
	Update(context.Context, string, *TurboOSLogRequest) (*TurboOSLog, *Response, error)
	Delete(context.Context, string) (*Response, error)
}

// TurboOSLogsServiceOp handles communication with the Turbo OS logs related
// methods of the Zentral API.
type TurboOSLogsServiceOp struct {
	client *Client
}

var _ TurboOSLogsService = &TurboOSLogsServiceOp{}

// TurboOSLog represents a Zentral Turbo OS log
type TurboOSLog struct {
	ID          string  `json:"id,omitempty"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Predicate   *string `json:"predicate"`
	// Zentral returns start and end in naive UTC with whole seconds, e.g. "2026-12-01T10:00:00".
	Start   *string   `json:"start"`
	End     *string   `json:"end"`
	Last    *string   `json:"last"`
	Level   string    `json:"level"`
	MaxSize int64     `json:"max_size"`
	Version int       `json:"version"`
	JobID   string    `json:"job_id"`
	Created Timestamp `json:"created_at,omitempty"`
	Updated Timestamp `json:"updated_at,omitempty"`
}

func (tol TurboOSLog) String() string {
	return Stringify(tol)
}

// TurboOSLogRequest represents a request to create or update a Turbo OS log
type TurboOSLogRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Predicate   *string `json:"predicate"`
	// Zentral converts start and end to naive UTC and drops the fractional seconds, so send them
	// in that form to get the same value back.
	Start *string `json:"start"`
	End   *string `json:"end"`
	Last  *string `json:"last"`
	// Always sent, because Zentral rejects a partial PUT. Zentral also rejects "" and 0, so set both,
	// e.g. "default" and 1 GiB, the defaults of Zentral.
	Level   string `json:"level"`
	MaxSize int64  `json:"max_size"`
}

type listTOLOptions struct {
	Name string `url:"name,omitempty"`
}

// List lists all the Turbo OS logs.
func (s *TurboOSLogsServiceOp) List(ctx context.Context, opt *ListOptions) ([]TurboOSLog, *Response, error) {
	return s.list(ctx, opt, nil)
}

// GetByID retrieves a Turbo OS log by id.
func (s *TurboOSLogsServiceOp) GetByID(ctx context.Context, tolID string) (*TurboOSLog, *Response, error) {
	if len(tolID) < 1 {
		return nil, nil, NewArgError("tolID", "cannot be blank")
	}

	path := fmt.Sprintf("%s%s/", tolBasePath, tolID)

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}

	tol := new(TurboOSLog)

	resp, err := s.client.Do(ctx, req, tol)
	if err != nil {
		return nil, resp, err
	}

	return tol, resp, err
}

// GetByName retrieves a Turbo OS log by name.
func (s *TurboOSLogsServiceOp) GetByName(ctx context.Context, name string) (*TurboOSLog, *Response, error) {
	if len(name) < 1 {
		return nil, nil, NewArgError("name", "cannot be blank")
	}

	listTOLOpt := &listTOLOptions{Name: name}

	tols, resp, err := s.list(ctx, nil, listTOLOpt)
	if err != nil {
		return nil, resp, err
	}
	if len(tols) < 1 {
		return nil, resp, nil
	}

	return &tols[0], resp, err
}

// Create a new Turbo OS log.
func (s *TurboOSLogsServiceOp) Create(ctx context.Context, createRequest *TurboOSLogRequest) (*TurboOSLog, *Response, error) {
	if createRequest == nil {
		return nil, nil, NewArgError("createRequest", "cannot be nil")
	}

	req, err := s.client.NewRequest(ctx, http.MethodPost, tolBasePath, createRequest)
	if err != nil {
		return nil, nil, err
	}

	tol := new(TurboOSLog)
	resp, err := s.client.Do(ctx, req, tol)
	if err != nil {
		return nil, resp, err
	}

	return tol, resp, err
}

// Update a Turbo OS log.
func (s *TurboOSLogsServiceOp) Update(ctx context.Context, tolID string, updateRequest *TurboOSLogRequest) (*TurboOSLog, *Response, error) {
	if len(tolID) < 1 {
		return nil, nil, NewArgError("tolID", "cannot be blank")
	}

	if updateRequest == nil {
		return nil, nil, NewArgError("updateRequest", "cannot be nil")
	}

	path := fmt.Sprintf("%s%s/", tolBasePath, tolID)

	req, err := s.client.NewRequest(ctx, http.MethodPut, path, updateRequest)
	if err != nil {
		return nil, nil, err
	}

	tol := new(TurboOSLog)
	resp, err := s.client.Do(ctx, req, tol)
	if err != nil {
		return nil, resp, err
	}

	return tol, resp, err
}

// Delete a Turbo OS log.
func (s *TurboOSLogsServiceOp) Delete(ctx context.Context, tolID string) (*Response, error) {
	if len(tolID) < 1 {
		return nil, NewArgError("tolID", "cannot be blank")
	}

	path := fmt.Sprintf("%s%s/", tolBasePath, tolID)

	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)

	return resp, err
}

// Helper method for listing Turbo OS logs
func (s *TurboOSLogsServiceOp) list(ctx context.Context, opt *ListOptions, tolOpt *listTOLOptions) ([]TurboOSLog, *Response, error) {
	path := tolBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, nil, err
	}
	path, err = addOptions(path, tolOpt)
	if err != nil {
		return nil, nil, err
	}

	return resolveAllPages[TurboOSLog](ctx, s.client, path)
}
