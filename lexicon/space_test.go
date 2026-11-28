package lexicon

import (
	"encoding/json"
	"reflect"
	"testing"
)

const spaceDeclarationJSON = `{
  "lexicon": 1,
  "id": "place.stream.personal",
  "defs": {
    "main": {
      "type": "space",
      "description": "Private Streamplace records stored on the user's PDS.",
      "key": "literal:self",
      "title": "Streamplace private data",
      "title:lang": {"en": "Streamplace private data"},
      "collections": ["place.stream.multistream.target"]
    }
  }
}`

const spacePermissionSetJSON = `{
  "lexicon": 1,
  "id": "place.stream.authFull",
  "defs": {
    "main": {
      "type": "permission-set",
      "title": "Full Streamplace Access",
      "detail": "Full access to all Streamplace features and data.",
      "permissions": [
        {
          "type": "permission",
          "resource": "space",
          "spaceType": "place.stream.personal",
          "authority": "self",
          "skey": "*",
          "collection": ["place.stream.multistream.target"],
          "action": ["read", "create", "update", "delete"],
          "manage": ["create"]
        }
      ]
    }
  }
}`

func parseSchema(t *testing.T, doc string) *SchemaFile {
	t.Helper()
	var sf SchemaFile
	if err := json.Unmarshal([]byte(doc), &sf); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := sf.FinishParse(); err != nil {
		t.Fatalf("FinishParse: %v", err)
	}
	if err := sf.CheckSchema(); err != nil {
		t.Fatalf("CheckSchema: %v", err)
	}
	return &sf
}

func TestSpaceDeclarationRoundTrip(t *testing.T) {
	sf := parseSchema(t, spaceDeclarationJSON)

	space, ok := sf.Defs["main"].Inner.(SchemaSpace)
	if !ok {
		t.Fatalf("main def is %T, want SchemaSpace", sf.Defs["main"].Inner)
	}
	if space.Key != "literal:self" {
		t.Errorf("key: got %q", space.Key)
	}
	if space.Title == nil || *space.Title != "Streamplace private data" {
		t.Errorf("title: got %+v", space)
	}
	if got := space.TitleLang["en"]; got != "Streamplace private data" {
		t.Errorf("title:lang[en]: got %q", got)
	}
	if !reflect.DeepEqual(space.Collections, []string{"place.stream.multistream.target"}) {
		t.Errorf("collections: got %v", space.Collections)
	}

	bs, err := json.Marshal(sf)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back SchemaFile
	if err := json.Unmarshal(bs, &back); err != nil {
		t.Fatalf("unmarshal round trip: %v", err)
	}
	if err := back.FinishParse(); err != nil {
		t.Fatalf("FinishParse round trip: %v", err)
	}
	if err := back.CheckSchema(); err != nil {
		t.Fatalf("CheckSchema round trip: %v", err)
	}
	if !reflect.DeepEqual(sf.Defs["main"], back.Defs["main"]) {
		t.Errorf("space def changed across round trip:\n got %#v\nwant %#v", back.Defs["main"], sf.Defs["main"])
	}

	// The raw JSON must still carry every field, including title:lang.
	var raw struct {
		Defs map[string]map[string]any `json:"defs"`
	}
	if err := json.Unmarshal(bs, &raw); err != nil {
		t.Fatal(err)
	}
	main := raw.Defs["main"]
	if main["key"] != "literal:self" || main["title"] != "Streamplace private data" {
		t.Errorf("raw round trip lost space fields: %v", main)
	}
	if langs, ok := main["title:lang"].(map[string]any); !ok || langs["en"] == nil {
		t.Errorf("raw round trip lost title:lang: %v", main["title:lang"])
	}
}

func TestSpacePermissionRoundTrip(t *testing.T) {
	sf := parseSchema(t, spacePermissionSetJSON)

	set, ok := sf.Defs["main"].Inner.(SchemaPermissionSet)
	if !ok {
		t.Fatalf("main def is %T, want SchemaPermissionSet", sf.Defs["main"].Inner)
	}
	if len(set.Permissions) != 1 {
		t.Fatalf("permissions: got %d", len(set.Permissions))
	}
	perm := set.Permissions[0]
	if perm.Resource != "space" || perm.SpaceType != "place.stream.personal" {
		t.Errorf("space permission identity: %#v", perm)
	}
	if perm.Authority != "self" || perm.SKey != "*" {
		t.Errorf("space selector: authority=%q skey=%q", perm.Authority, perm.SKey)
	}
	if !reflect.DeepEqual(perm.Collection, []string{"place.stream.multistream.target"}) {
		t.Errorf("collections: got %v", perm.Collection)
	}
	if !reflect.DeepEqual(perm.Action, []string{"read", "create", "update", "delete"}) {
		t.Errorf("actions: got %v", perm.Action)
	}
	if !reflect.DeepEqual(perm.Manage, []string{"create"}) {
		t.Errorf("manage: got %v", perm.Manage)
	}

	bs, err := json.Marshal(sf)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back SchemaFile
	if err := json.Unmarshal(bs, &back); err != nil {
		t.Fatalf("unmarshal round trip: %v", err)
	}
	if err := back.FinishParse(); err != nil {
		t.Fatalf("FinishParse round trip: %v", err)
	}
	if err := back.CheckSchema(); err != nil {
		t.Fatalf("CheckSchema round trip: %v", err)
	}
	backSet := back.Defs["main"].Inner.(SchemaPermissionSet)
	if !reflect.DeepEqual(set.Permissions, backSet.Permissions) {
		t.Errorf("permission changed across round trip:\n got %#v\nwant %#v", backSet.Permissions, set.Permissions)
	}

	// Every space parameter must survive serialization by name.
	var raw struct {
		Defs map[string]struct {
			Permissions []map[string]any `json:"permissions"`
		} `json:"defs"`
	}
	if err := json.Unmarshal(bs, &raw); err != nil {
		t.Fatal(err)
	}
	got := raw.Defs["main"].Permissions[0]
	for _, field := range []string{"spaceType", "authority", "skey", "collection", "action", "manage"} {
		if _, ok := got[field]; !ok {
			t.Errorf("round trip dropped %q: %v", field, got)
		}
	}
}

func TestSpaceDefinitionValidation(t *testing.T) {
	parseSchema(t, `{"lexicon":1,"id":"com.example.space","defs":{"main":{"type":"space","key":"tid","collections":["com.example.record"]}}}`)

	cases := []struct {
		name string
		doc  string
	}{
		{"wildcard collection", `{"lexicon":1,"id":"com.example.space","defs":{"main":{"type":"space","key":"tid","collections":["*"]}}}`},
		{"missing key", `{"lexicon":1,"id":"com.example.space","defs":{"main":{"type":"space","collections":[]}}}`},
		{"bad collection", `{"lexicon":1,"id":"com.example.space","defs":{"main":{"type":"space","key":"tid","collections":["not an nsid"]}}}`},
		{"empty title", `{"lexicon":1,"id":"com.example.space","defs":{"main":{"type":"space","key":"tid","title":"","collections":[]}}}`},
		{"empty localized title", `{"lexicon":1,"id":"com.example.space","defs":{"main":{"type":"space","key":"tid","title:lang":{"en":""},"collections":[]}}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var sf SchemaFile
			if err := json.Unmarshal([]byte(tc.doc), &sf); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if err := sf.FinishParse(); err != nil {
				t.Fatalf("FinishParse: %v", err)
			}
			if err := sf.CheckSchema(); err == nil {
				t.Fatal("CheckSchema succeeded, want error")
			}
		})
	}
}

func TestSpacePermissionValidation(t *testing.T) {
	base := `{"type":"permission","resource":"space","spaceType":"place.stream.personal"}`
	cases := []struct {
		name string
		perm string
	}{
		{"missing spaceType", `{"type":"permission","resource":"space"}`},
		{"wildcard spaceType", `{"type":"permission","resource":"space","spaceType":"*"}`},
		{"invalid spaceType", `{"type":"permission","resource":"space","spaceType":"not an nsid"}`},
		{"invalid authority", `{"type":"permission","resource":"space","spaceType":"place.stream.personal","authority":"not a did"}`},
		{"invalid skey", `{"type":"permission","resource":"space","spaceType":"place.stream.personal","skey":"not a key!"}`},
		{"invalid collection", `{"type":"permission","resource":"space","spaceType":"place.stream.personal","collection":["nope"]}`},
		{"invalid action", `{"type":"permission","resource":"space","spaceType":"place.stream.personal","action":["share"]}`},
		{"invalid manage", `{"type":"permission","resource":"space","spaceType":"place.stream.personal","manage":["read"]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := SchemaPermission{}
			if err := json.Unmarshal([]byte(tc.perm), &s); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if err := s.CheckSchema(); err == nil {
				t.Fatal("CheckSchema succeeded, want error")
			}
		})
	}

	// Wildcards allowed where proposal 0016 allows them.
	s := SchemaPermission{}
	wide := `{"type":"permission","resource":"space","spaceType":"place.stream.personal","authority":"*","skey":"*","collection":["*"],"action":["read_self"],"manage":["update","delete"]}`
	if err := json.Unmarshal([]byte(wide), &s); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckSchema(); err != nil {
		t.Fatalf("wildcard permission rejected: %v", err)
	}
	if err := json.Unmarshal([]byte(base), &s); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckSchema(); err != nil {
		t.Fatalf("minimal space permission rejected: %v", err)
	}
}

func TestSpaceRefFormat(t *testing.T) {
	validDoc := `{"lexicon":1,"id":"com.example.spaceCall","defs":{"main":{"type":"procedure","input":{"encoding":"application/json","schema":{"type":"object","required":["space"],"properties":{"space":{"type":"string","format":"space-ref"}}}}}}}`
	parseSchema(t, validDoc)

	invalidDoc := `{"lexicon":1,"id":"com.example.spaceCall","defs":{"main":{"type":"procedure","input":{"encoding":"application/json","schema":{"type":"object","properties":{"space":{"type":"string","format":"space-ref!"}}}}}}}`
	var sf SchemaFile
	if err := json.Unmarshal([]byte(invalidDoc), &sf); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := sf.FinishParse(); err != nil {
		t.Fatalf("FinishParse: %v", err)
	}
	if err := sf.CheckSchema(); err == nil {
		t.Fatal("unknown format accepted")
	}
}

func TestSpaceURIFormats(t *testing.T) {
	const ref = "at:space/did:plc:abc123/com.example.space/self"
	const repo = ref + "/did:web:example.com"
	const collection = repo + "/com.example.record"
	const record = collection + "/rkey"

	tests := []struct {
		name     string
		value    string
		spaceRef bool
		atURI    bool
	}{
		{"space", ref, true, true},
		{"space record", record, false, true},
		{"public record", "at://alice.example/com.example.record/rkey", false, true},
		{"draft space syntax", "at://did:plc:abc123/space/com.example.space/self", false, false},
		{"space repo", repo, false, false},
		{"space collection", collection, false, false},
		{"authority handle", "at:space/alice.example/com.example.space/self", false, false},
		{"author handle", ref + "/alice.example/com.example.record/rkey", false, false},
		{"invalid space type", "at:space/did:plc:abc123/invalid/self", false, false},
		{"invalid space key", "at:space/did:plc:abc123/com.example.space/..", false, false},
		{"invalid collection", repo + "/invalid/rkey", false, false},
		{"invalid record key", collection + "/.", false, false},
		{"trailing slash", record + "/", false, false},
		{"query", ref + "?key=value", false, false},
		{"fragment", record + "#fragment", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, format := range []struct {
				name  string
				valid bool
			}{
				{"space-ref", tc.spaceRef},
				{"at-uri", tc.atURI},
			} {
				s := SchemaString{Type: "string", Format: &format.name}
				if err := s.Validate(tc.value, 0); (err == nil) != format.valid {
					t.Errorf("%s %q: valid = %t, want %t (error: %v)", format.name, tc.value, err == nil, format.valid, err)
				}
			}
		})
	}
}
