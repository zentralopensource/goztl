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

var tolListJSONResponse = `
{
    "count": 1,
    "next": null,
    "previous": null,
    "results": [
    {
        "id": "a1b2c3d4-0000-1111-2222-333344445555",
        "name": "Software update logs",
        "description": "a description",
        "predicate": "subsystem == \"com.apple.SoftwareUpdate\"",
        "start": null,
        "end": null,
        "last": "2h",
        "level": "info",
        "max_size": 1073741824,
        "version": 1,
        "job_id": "b0000000-1111-2222-3333-444455556666",
        "created_at": "2022-07-22T01:02:03.444444",
        "updated_at": "2022-07-22T01:02:03.444444"
    }
    ]
}
`

var tolGetJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Software update logs",
    "description": "a description",
    "predicate": "subsystem == \"com.apple.SoftwareUpdate\"",
    "start": null,
    "end": null,
    "last": "2h",
    "level": "info",
    "max_size": 1073741824,
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

var tolCreateJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Software update logs",
    "description": "a description",
    "predicate": "subsystem == \"com.apple.SoftwareUpdate\"",
    "start": null,
    "end": null,
    "last": "2h",
    "level": "info",
    "max_size": 1073741824,
    "version": 1,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

var tolUpdateJSONResponse = `
{
    "id": "a1b2c3d4-0000-1111-2222-333344445555",
    "name": "Software update logs v2",
    "description": "an updated description",
    "predicate": null,
    "start": "2026-12-01T10:00:00",
    "end": "2026-12-01T12:00:00",
    "last": null,
    "level": "debug",
    "max_size": 1048576,
    "version": 2,
    "job_id": "b0000000-1111-2222-3333-444455556666",
    "created_at": "2022-07-22T01:02:03.444444",
    "updated_at": "2022-07-22T01:02:03.444444"
}
`

func tolWant() *TurboOSLog {
	return &TurboOSLog{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Software update logs",
		Description: "a description",
		Predicate:   String(`subsystem == "com.apple.SoftwareUpdate"`),
		Last:        String("2h"),
		Level:       "info",
		MaxSize:     1073741824,
		Version:     1,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
}

func TestTurboOSLogsService_List(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/os_logs/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, tolListJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboOSLogs.List(ctx, nil)
	if err != nil {
		t.Errorf("TurboOSLogs.List returned error: %v", err)
	}

	want := []TurboOSLog{*tolWant()}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboOSLogs.List returned %+v, want %+v", got, want)
	}
}

func TestTurboOSLogsService_GetByID(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/os_logs/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, tolGetJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboOSLogs.GetByID(ctx, "a1b2c3d4-0000-1111-2222-333344445555")
	if err != nil {
		t.Errorf("TurboOSLogs.GetByID returned error: %v", err)
	}

	want := tolWant()
	if !cmp.Equal(got, want) {
		t.Errorf("TurboOSLogs.GetByID returned %+v, want %+v", got, want)
	}
}

func TestTurboOSLogsService_GetByName(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/os_logs/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", "application/json")
		testQueryArg(t, r, "name", "Software update logs")
		fmt.Fprint(w, tolListJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboOSLogs.GetByName(ctx, "Software update logs")
	if err != nil {
		t.Errorf("TurboOSLogs.GetByName returned error: %v", err)
	}

	want := tolWant()
	if !cmp.Equal(got, want) {
		t.Errorf("TurboOSLogs.GetByName returned %+v, want %+v", got, want)
	}
}

func TestTurboOSLogsService_Create(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	createRequest := &TurboOSLogRequest{
		Name:        "Software update logs",
		Description: "a description",
		Predicate:   String(`subsystem == "com.apple.SoftwareUpdate"`),
		Last:        String("2h"),
		Level:       "info",
		MaxSize:     1073741824,
	}

	mux.HandleFunc("/turbo/os_logs/", func(w http.ResponseWriter, r *http.Request) {
		v := new(TurboOSLogRequest)
		err := json.NewDecoder(r.Body).Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "POST")
		testHeader(t, r, "Accept", "application/json")
		testHeader(t, r, "Content-Type", "application/json")
		assert.Equal(t, createRequest, v)

		fmt.Fprint(w, tolCreateJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboOSLogs.Create(ctx, createRequest)
	if err != nil {
		t.Errorf("TurboOSLogs.Create returned error: %v", err)
	}

	want := tolWant()
	if !cmp.Equal(got, want) {
		t.Errorf("TurboOSLogs.Create returned %+v, want %+v", got, want)
	}
}

func TestTurboOSLogsService_Update(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	updateRequest := &TurboOSLogRequest{
		Name:        "Software update logs v2",
		Description: "an updated description",
		Start:       String("2026-12-01T10:00:00"),
		End:         String("2026-12-01T12:00:00"),
		Level:       "debug",
		MaxSize:     1048576,
	}

	mux.HandleFunc("/turbo/os_logs/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		v := new(TurboOSLogRequest)
		err := json.NewDecoder(r.Body).Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "PUT")
		testHeader(t, r, "Accept", "application/json")
		testHeader(t, r, "Content-Type", "application/json")
		assert.Equal(t, updateRequest, v)
		fmt.Fprint(w, tolUpdateJSONResponse)
	})

	ctx := context.Background()
	got, _, err := client.TurboOSLogs.Update(ctx, "a1b2c3d4-0000-1111-2222-333344445555", updateRequest)
	if err != nil {
		t.Errorf("TurboOSLogs.Update returned error: %v", err)
	}

	want := &TurboOSLog{
		ID:          "a1b2c3d4-0000-1111-2222-333344445555",
		Name:        "Software update logs v2",
		Description: "an updated description",
		Start:       String("2026-12-01T10:00:00"),
		End:         String("2026-12-01T12:00:00"),
		Level:       "debug",
		MaxSize:     1048576,
		Version:     2,
		JobID:       "b0000000-1111-2222-3333-444455556666",
		Created:     Timestamp{referenceTime},
		Updated:     Timestamp{referenceTime},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("TurboOSLogs.Update returned %+v, want %+v", got, want)
	}
}

func TestTurboOSLogsService_Update_SendsEveryAttribute(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	updateRequest := &TurboOSLogRequest{
		Name:        "Software update logs v2",
		Description: "an updated description",
		Predicate:   String(`subsystem == "com.apple.SoftwareUpdate"`),
	}

	mux.HandleFunc("/turbo/os_logs/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		v := map[string]any{}
		err := json.NewDecoder(r.Body).Decode(&v)
		if err != nil {
			t.Fatal(err)
		}
		testMethod(t, r, "PUT")
		assert.Equal(t, map[string]any{
			"name":        "Software update logs v2",
			"description": "an updated description",
			"predicate":   `subsystem == "com.apple.SoftwareUpdate"`,
			"start":       nil,
			"end":         nil,
			"last":        nil,
			"level":       "",
			"max_size":    float64(0),
		}, v)
		fmt.Fprint(w, tolUpdateJSONResponse)
	})

	ctx := context.Background()
	_, _, err := client.TurboOSLogs.Update(ctx, "a1b2c3d4-0000-1111-2222-333344445555", updateRequest)
	if err != nil {
		t.Errorf("TurboOSLogs.Update returned error: %v", err)
	}
}

func TestTurboOSLogsService_Delete(t *testing.T) {
	client, mux, teardown := setup()
	defer teardown()

	mux.HandleFunc("/turbo/os_logs/a1b2c3d4-0000-1111-2222-333344445555/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := context.Background()
	_, err := client.TurboOSLogs.Delete(ctx, "a1b2c3d4-0000-1111-2222-333344445555")
	if err != nil {
		t.Errorf("TurboOSLogs.Delete returned error: %v", err)
	}
}
