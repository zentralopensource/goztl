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

var tsdListJSONResponse = `
{
    "count": 1,
    "next": null,
    "previous": null,
    "results": [
    {
        "id": "a1b2c3d4-0000-1111-2222-333344445555",
        "name": "Default sysdiagnose",
        "description": "a description",
        "version": 1,
        "job_id": "b0000000-1111-2222-3333-444455556666",
        "created_at": "2022-07-22T01:02:03.444444",
        "updated_at": "2022-07-22T01:02:03.444444"
    }
    ]
}
`

var tsdGetJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Default sysdiagnose",
    "description": "a description",
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

var tsdCreateJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Default sysdiagnose",
    "description": "a description",
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

var tsdUpdateJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Default sysdiagnose v2",
    "description": "an updated description",
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

func TestTurboSysdiagnosesService_List(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/sysdiagnoses/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, tsdListJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboSysdiagnoses.List(ctx, nil)
	if err != nil {
		t.Errorf("TurboSysdiagnoses.List returned error: %v", err)
	}

	want := []TurboSysdiagnose{
		{
			ID:          "a1b2c3d4-0000-1111-2222-333344445555",
			Name:        "Default sysdiagnose",
			Description: "a description",
			Version:     1,
			JobID:       "b0000000-1111-2222-3333-444455556666",
			Created:     Timestamp{referenceTime},
			Updated:     Timestamp{referenceTime},
		},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboSysdiagnoses.List returned %+v, want %+v", got, want)
	}
}

func TestTurboSysdiagnosesService_GetByID(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/sysdiagnoses/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, tsdGetJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboSysdiagnoses.GetByID(ctx, "a1b2c3d4-0000-1111-2222-333344445555")
	if err != nil {
		t.Errorf("TurboSysdiagnoses.GetByID returned error: %v", err)
	}

	want := &TurboSysdiagnose{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Default sysdiagnose",
		Description: "a description",
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboSysdiagnoses.GetByID returned %+v, want %+v", got, want)
	}
}

func TestTurboSysdiagnosesService_GetByName(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/sysdiagnoses/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		testQueryArg(t, r, "name", "Default sysdiagnose")
		fmt.Fprint(w, tsdListJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboSysdiagnoses.GetByName(ctx, "Default sysdiagnose")
	if err != nil {
		t.Errorf("TurboSysdiagnoses.GetByName returned error: %v", err)
	}

	want := &TurboSysdiagnose{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Default sysdiagnose",
		Description: "a description",
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboSysdiagnoses.GetByName returned %+v, want %+v", got, want)
	}
}

func TestTurboSysdiagnosesService_Create(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	createRequest := &TurboSysdiagnoseRequest{
		Name:        "Default sysdiagnose",
		Description: "a description",
	}

	mux.HandleFunc("/turbo/sysdiagnoses/", func(w http.ResponseWriter, r *http.Request) {
		v := new(TurboSysdiagnoseRequest)
		err := json.NewDecoder(r.Body).Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "POST")
		testHeader(t, r, "Accept", "application/json")
		testHeader(t, r, "Content-Type", "application/json")
		assert.Equal(t, createRequest, v)

		fmt.Fprint(w, tsdCreateJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboSysdiagnoses.Create(ctx, createRequest)
	if err != nil {
		t.Errorf("TurboSysdiagnoses.Create returned error: %v", err)
	}

	want := &TurboSysdiagnose{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Default sysdiagnose",
		Description: "a description",
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboSysdiagnoses.Create returned %+v, want %+v", got, want)
	}
}

func TestTurboSysdiagnosesService_Update(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	updateRequest := &TurboSysdiagnoseRequest{
		Name:        "Default sysdiagnose v2",
		Description: "an updated description",
	}

	mux.HandleFunc("/turbo/sysdiagnoses/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		v := new(TurboSysdiagnoseRequest)
		err := json.NewDecoder(r.Body).Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "PUT")
		testHeader(t, r, "Accept", "application/json")
		testHeader(t, r, "Content-Type", "application/json")
		assert.Equal(t, updateRequest, v)
		fmt.Fprint(w, tsdUpdateJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboSysdiagnoses.Update(ctx, "a1b2c3d4-0000-1111-2222-333344445555", updateRequest)
	if err != nil {
		t.Errorf("TurboSysdiagnoses.Update returned error: %v", err)
	}

	want := &TurboSysdiagnose{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Default sysdiagnose v2",
		Description: "an updated description",
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboSysdiagnoses.Update returned %+v, want %+v", got, want)
	}
}

func TestTurboSysdiagnosesService_Delete(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/sysdiagnoses/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := context.Background()
	_, err := client.TurboSysdiagnoses.Delete(ctx, "a1b2c3d4-0000-1111-2222-333344445555")
	if err != nil {
		t.Errorf("TurboSysdiagnoses.Delete returned error: %v", err)
	}
}
