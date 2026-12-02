package goztl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
)

var tfeListJSONResponse = `
{
    "count": 1,
    "next": null,
    "previous": null,
    "results": [
    {
        "id": "a1b2c3d4-0000-1111-2222-333344445555",
        "name": "Support files",
        "description": "a description",
        "patterns": ["/var/log/install.log*"],
        "max_size": 104857600,
        "version": 1,
        "job_id": "b0000000-1111-2222-3333-444455556666",
        "created_at": "2022-07-22T01:02:03.444444",
        "updated_at": "2022-07-22T01:02:03.444444"
    }
    ]
}
`

var tfeGetJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Support files",
    "description": "a description",
    "patterns": ["/var/log/install.log*"],
    "max_size": 104857600,
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

var tfeCreateJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Support files",
    "description": "a description",
    "patterns": ["/var/log/install.log*"],
    "max_size": 104857600,
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

var tfeUpdateJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Support files v2",
    "description": "an updated description",
    "patterns": ["/var/log/install.log*", "/Library/Logs/Munki/*.log"],
    "max_size": 1048576,
    "version": 2,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

func TestTurboFileExportsService_List(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/file_exports/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, tfeListJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboFileExports.List(ctx, nil)
	if err != nil {
		t.Errorf("TurboFileExports.List returned error: %v", err)
	}

	want := []TurboFileExport{
		{
			ID:          "a1b2c3d4-0000-1111-2222-333344445555",
			Name:        "Support files",
			Description: "a description",
			Patterns:    []string{"/var/log/install.log*"},
			MaxSize:     104857600,
			Version:     1,
			JobID:       "b0000000-1111-2222-3333-444455556666",
			Created:     Timestamp{referenceTime},
			Updated:     Timestamp{referenceTime},
		},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboFileExports.List returned %+v, want %+v", got, want)
	}
}

func TestTurboFileExportsService_GetByID(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/file_exports/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, tfeGetJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboFileExports.GetByID(ctx, "a1b2c3d4-0000-1111-2222-333344445555")
	if err != nil {
		t.Errorf("TurboFileExports.GetByID returned error: %v", err)
	}

	want := &TurboFileExport{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Support files",
		Description: "a description",
		Patterns:    []string{"/var/log/install.log*"},
		MaxSize:     104857600,
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboFileExports.GetByID returned %+v, want %+v", got, want)
	}
}

func TestTurboFileExportsService_GetByName(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/file_exports/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		testQueryArg(t, r, "name", "Support files")
		fmt.Fprint(w, tfeListJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboFileExports.GetByName(ctx, "Support files")
	if err != nil {
		t.Errorf("TurboFileExports.GetByName returned error: %v", err)
	}

	want := &TurboFileExport{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Support files",
		Description: "a description",
		Patterns:    []string{"/var/log/install.log*"},
		MaxSize:     104857600,
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboFileExports.GetByName returned %+v, want %+v", got, want)
	}
}

func TestTurboFileExportsService_Create(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	createRequest := &TurboFileExportRequest{
		Name:        "Support files",
		Description: "a description",
		Patterns:    []string{"/var/log/install.log*"},
		MaxSize:     104857600,
	}

	mux.HandleFunc("/turbo/file_exports/", func(w http.ResponseWriter, r *http.Request) {
		v := new(TurboFileExportRequest)
		err := json.NewDecoder(r.Body).Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "POST")
		testHeader(t, r, "Accept", "application/json")
		testHeader(t, r, "Content-Type", "application/json")
		assert.Equal(t, createRequest, v)

		fmt.Fprint(w, tfeCreateJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboFileExports.Create(ctx, createRequest)
	if err != nil {
		t.Errorf("TurboFileExports.Create returned error: %v", err)
	}

	want := &TurboFileExport{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Support files",
		Description: "a description",
		Patterns:    []string{"/var/log/install.log*"},
		MaxSize:     104857600,
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboFileExports.Create returned %+v, want %+v", got, want)
	}
}

func TestTurboFileExportsService_Update(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	updateRequest := &TurboFileExportRequest{
		Name:        "Support files v2",
		Description: "an updated description",
		Patterns:    []string{"/var/log/install.log*", "/Library/Logs/Munki/*.log"},
		MaxSize:     1048576,
	}

	mux.HandleFunc("/turbo/file_exports/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		v := new(TurboFileExportRequest)
		err := json.NewDecoder(r.Body).Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "PUT")
		testHeader(t, r, "Accept", "application/json")
		testHeader(t, r, "Content-Type", "application/json")
		assert.Equal(t, updateRequest, v)
		fmt.Fprint(w, tfeUpdateJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboFileExports.Update(ctx, "a1b2c3d4-0000-1111-2222-333344445555", updateRequest)
	if err != nil {
		t.Errorf("TurboFileExports.Update returned error: %v", err)
	}

	want := &TurboFileExport{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Support files v2",
		Description: "an updated description",
		Patterns:    []string{"/var/log/install.log*", "/Library/Logs/Munki/*.log"},
		MaxSize:     1048576,
		Version:     2,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboFileExports.Update returned %+v, want %+v", got, want)
	}
}

func TestTurboFileExportsService_Update_AlwaysSendsMaxSize(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	updateRequest := &TurboFileExportRequest{
		Name:        "Support files v2",
		Description: "an updated description",
		Patterns:    []string{"/var/log/install.log*"},
	}

	mux.HandleFunc("/turbo/file_exports/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		v := map[string]any{}
		err := json.NewDecoder(r.Body).Decode(&v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "PUT")
		assert.Contains(t, v, "max_size")
		assert.Equal(t, float64(0), v["max_size"])
		fmt.Fprint(w, tfeUpdateJSONResponse)
	})

	ctx := context.Background()
	_, _, err := client.TurboFileExports.Update(ctx, "a1b2c3d4-0000-1111-2222-333344445555", updateRequest)
	if err != nil {
		t.Errorf("TurboFileExports.Update returned error: %v", err)
	}
}

func TestTurboFileExportsService_Delete(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/file_exports/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := context.Background()
	_, err := client.TurboFileExports.Delete(ctx, "a1b2c3d4-0000-1111-2222-333344445555")
	if err != nil {
		t.Errorf("TurboFileExports.Delete returned error: %v", err)
	}
}
