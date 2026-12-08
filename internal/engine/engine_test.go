package engine

import (
	"encoding/json"
	"testing"
)

func TestOpenable(t *testing.T) {
	for u, want := range map[string]bool{
		"https://www.siemens.com/mes":     true,
		"http://example.org":              true,
		"magnet:?xt=urn:btih:abc":         true,
		"//example.org/x":                 true,
		"":                                false,
		"http:///go/v1/AaHYgEpiTa5Qaxe_z": false,
		"/go/v1/AaHYgEpiTa5Qaxe_z":        false,
		"http://go/v1/AR-PUHAGG":          false,
		"http://[2001:db8::1]/x":          true,
		"https://1.1.1.1/":                true,
		"https://":                        false,
	} {
		if got := Openable(u); got != want {
			t.Errorf("Openable(%q) = %v, want %v", u, got, want)
		}
	}
}

// Brave's cloaked web links are dropped, its working ones (videos) kept, and
// an engine left with nothing says why.
func TestCloakedLinksDropped(t *testing.T) {
	body := `{"results":[
	  {"url":"http:///go/v1/AaHYgEpiTa5Qaxe","title":"Siemens MES","engine":"brave"},
	  {"url":"https://www.youtube.com/watch?v=TXd9Uf8nM9Y","title":"MES video","engine":"brave"},
	  {"url":"http:///go/v1/BbHYgEpiTa5Qaxe","title":"Other","engine":"brave2"},
	  {"url":"https://www.siemens.com/mes","title":"Siemens","engine":"google"}
	],"unresponsive_engines":[]}`
	var r raw
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	out := r.response()
	if len(out.Results) != 2 {
		t.Fatalf("results = %+v, want the two openable ones", out.Results)
	}
	for _, x := range out.Results {
		if !Openable(x.URL) {
			t.Errorf("kept %q", x.URL)
		}
	}
	if len(out.Unresponsive) != 1 || out.Unresponsive[0].Engine != "brave2" {
		t.Errorf("unresponsive = %+v, want brave2 only (brave still gave a working link)", out.Unresponsive)
	}
}
