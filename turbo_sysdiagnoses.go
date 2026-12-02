package goztl

import (
	"context"
	"fmt"
	"net/http"
)

const tsdBasePath = "turbo/sysdiagnoses/"

// TurboSysdiagnosesService is an interface for interfacing with the Turbo sysdiagnoses
// endpoints of the Zentral API
type TurboSysdiagnosesService interface {
	List(context.Context, *ListOptions) ([]TurboSysdiagnose, *Response, error)
	GetByID(context.Context, string) (*TurboSysdiagnose, *Response, error)
	GetByName(context.Context, string) (*TurboSysdiagnose, *Response, error)
	Create(context.Context, *TurboSysdiagnoseRequest) (*TurboSysdiagnose, *Response, error)
	Update(context.Context, string, *TurboSysdiagnoseRequest) (*TurboSysdiagnose, *Response, error)
	Delete(context.Context, string) (*Response, error)
}

// TurboSysdiagnosesServiceOp handles communication with the Turbo sysdiagnoses related
// methods of the Zentral API.
type TurboSysdiagnosesServiceOp struct {
	client *Client
}

var _ TurboSysdiagnosesService = &TurboSysdiagnosesServiceOp{}

// TurboSysdiagnose represents a Zentral Turbo sysdiagnose
type TurboSysdiagnose struct {
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     int       `json:"version"`
	JobID       string    `json:"job_id"`
	Created     Timestamp `json:"created_at,omitempty"`
	Updated     Timestamp `json:"updated_at,omitempty"`
}

func (tsd TurboSysdiagnose) String() string {
	return Stringify(tsd)
}

// TurboSysdiagnoseRequest represents a request to create or update a Turbo sysdiagnose
type TurboSysdiagnoseRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type listTSDOptions struct {
	Name string `url:"name,omitempty"`
}

// List lists all the Turbo sysdiagnoses.
func (s *TurboSysdiagnosesServiceOp) List(ctx context.Context, opt *ListOptions) ([]TurboSysdiagnose, *Response, error) {
	return s.list(ctx, opt, nil)
}

// GetByID retrieves a Turbo sysdiagnose by id.
func (s *TurboSysdiagnosesServiceOp) GetByID(ctx context.Context, tsdID string) (*TurboSysdiagnose, *Response, error) {
	if len(tsdID) < 1 {
		return nil, nil, NewArgError("tsdID", "cannot be blank")
	}

	path := fmt.Sprintf("%s%s/", tsdBasePath, tsdID)

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}

	tsd := new(TurboSysdiagnose)

	resp, err := s.client.Do(ctx, req, tsd)
	if err != nil {
		return nil, resp, err
	}

	return tsd, resp, err
}

// GetByName retrieves a Turbo sysdiagnose by name.
func (s *TurboSysdiagnosesServiceOp) GetByName(ctx context.Context, name string) (*TurboSysdiagnose, *Response, error) {
	if len(name) < 1 {
		return nil, nil, NewArgError("name", "cannot be blank")
	}

	listTSDOpt := &listTSDOptions{Name: name}

	tsds, resp, err := s.list(ctx, nil, listTSDOpt)
	if err != nil {
		return nil, resp, err
	}
	if len(tsds) < 1 {
		return nil, resp, nil
	}

	return &tsds[0], resp, err
}

// Create a new Turbo sysdiagnose.
func (s *TurboSysdiagnosesServiceOp) Create(ctx context.Context, createRequest *TurboSysdiagnoseRequest) (*TurboSysdiagnose, *Response, error) {
	if createRequest == nil {
		return nil, nil, NewArgError("createRequest", "cannot be nil")
	}

	req, err := s.client.NewRequest(ctx, http.MethodPost, tsdBasePath, createRequest)
	if err != nil {
		return nil, nil, err
	}

	tsd := new(TurboSysdiagnose)
	resp, err := s.client.Do(ctx, req, tsd)
	if err != nil {
		return nil, resp, err
	}

	return tsd, resp, err
}

// Update a Turbo sysdiagnose.
func (s *TurboSysdiagnosesServiceOp) Update(ctx context.Context, tsdID string, updateRequest *TurboSysdiagnoseRequest) (*TurboSysdiagnose, *Response, error) {
	if len(tsdID) < 1 {
		return nil, nil, NewArgError("tsdID", "cannot be blank")
	}

	if updateRequest == nil {
		return nil, nil, NewArgError("updateRequest", "cannot be nil")
	}

	path := fmt.Sprintf("%s%s/", tsdBasePath, tsdID)

	req, err := s.client.NewRequest(ctx, http.MethodPut, path, updateRequest)
	if err != nil {
		return nil, nil, err
	}

	tsd := new(TurboSysdiagnose)
	resp, err := s.client.Do(ctx, req, tsd)
	if err != nil {
		return nil, resp, err
	}

	return tsd, resp, err
}

// Delete a Turbo sysdiagnose.
func (s *TurboSysdiagnosesServiceOp) Delete(ctx context.Context, tsdID string) (*Response, error) {
	if len(tsdID) < 1 {
		return nil, NewArgError("tsdID", "cannot be blank")
	}

	path := fmt.Sprintf("%s%s/", tsdBasePath, tsdID)

	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)

	return resp, err
}

// Helper method for listing Turbo sysdiagnoses
func (s *TurboSysdiagnosesServiceOp) list(ctx context.Context, opt *ListOptions, tsdOpt *listTSDOptions) ([]TurboSysdiagnose, *Response, error) {
	path := tsdBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, nil, err
	}
	path, err = addOptions(path, tsdOpt)
	if err != nil {
		return nil, nil, err
	}

	return resolveAllPages[TurboSysdiagnose](ctx, s.client, path)
}
