package fnmusic

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Deleting one song sends its GUID with permanent deletion enabled.
func TestDeleteSingleTrackFile(t *testing.T) {
	var request struct {
		FolderPaths []string `json:"folderPaths"`
		TrackGUIDs  []string `json:"trackGUIDs"`
		Permanent   bool     `json:"isPermanent"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, incoming *http.Request) {
		if incoming.Method != http.MethodPost || incoming.URL.Path != apiPath+"/folder-view/delete" {
			t.Errorf("unexpected request: %s %s", incoming.Method, incoming.URL.Path)
			response.WriteHeader(http.StatusNotFound)
			return
		}
		if err := json.NewDecoder(incoming.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"code":0}`))
	}))
	defer server.Close()
	client, err := New(Config{Address: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	client.token = "test-session"
	if err := client.DeleteFolderItems(nil, []string{"song-guid"}, true); err != nil {
		t.Fatal(err)
	}
	if len(request.FolderPaths) != 0 || len(request.TrackGUIDs) != 1 || request.TrackGUIDs[0] != "song-guid" || !request.Permanent {
		t.Fatalf("unexpected deletion payload: %+v", request)
	}
}
