package simkl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnimeEpisodesTVDBCoordinatesAndAiredCompatibility(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/anime/episodes/900" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		_, _ = w.Write([]byte(`[
		 {"episode":7,"type":"episode","aired":true,"tvdb":{"season":2,"episode":7}},
		 {"episode":2,"season":0,"type":"special","aired":false,"tvdb":{"season":0,"episode":20}},
		 {"episode":1,"season":1,"aired":"2011-04-06"},
		 {"episode":3,"aired":null,"tvdb":{"episode":3}}
		]`))
	}))
	defer server.Close()
	client := NewClient("fixture", WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	episodes, _, err := client.Anime.GetEpisodes(context.Background(), 900)
	if err != nil || len(episodes) != 4 {
		t.Fatalf("episodes=%+v err=%v", episodes, err)
	}
	if episodes[0].Aired != "true" || episodes[0].SeasonKnown || *episodes[0].TVDB.Season != 2 || episodes[0].TVDB.Episode != 7 {
		t.Fatalf("regular episode lost mapping: %+v", episodes[0])
	}
	if episodes[1].Aired != "false" || !episodes[1].SeasonKnown || episodes[1].Season != 0 || *episodes[1].TVDB.Season != 0 {
		t.Fatalf("special season zero lost: %+v", episodes[1])
	}
	if episodes[2].Aired != "2011-04-06" || !episodes[2].SeasonKnown || episodes[3].TVDB.Season != nil {
		t.Fatal("legacy airdate or missing coordinate was changed")
	}
}

func TestEpisodeDecodeRejectsInvalidAiredAndClearsReusedFields(t *testing.T) {
	var ep Episode
	if err := json.Unmarshal([]byte(`{"episode":1,"aired":3}`), &ep); err == nil {
		t.Fatal("invalid aired accepted")
	}
	for _, data := range []string{`{"episode":1,"season":0,"aired":true,"tvdb":{"season":0,"episode":1}}`, `{"episode":2}`} {
		if err := json.Unmarshal([]byte(data), &ep); err != nil {
			t.Fatal(err)
		}
	}
	if ep.SeasonKnown || ep.TVDB != nil || ep.Aired != "" {
		t.Fatalf("reused stale episode evidence: %+v", ep)
	}
}
