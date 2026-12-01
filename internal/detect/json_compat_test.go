package detect

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestJSONCompatibilityPackageAcceptanceAndErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package.json")
	for _, raw := range []string{"", `null`, `{}`, `[]`, `{"NAME":"old","name":"new","scripts":{"test":"vitest","test":null},"DevDependencies":{"vitest":"*"}}`, `{"scripts":null}`, `{"name":42}`, `{"name":"\ud800"}`, "{\"name\":\"\xff\"}", `{"name":"ok"} {}`, `{"scripts":{"test":true}}`, `{"name":`, `{"name":"ok",}`} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		var want packageJSON
		wantErr := json.Unmarshal([]byte(raw), &want)
		if wantErr != nil {
			wantErr = fmt.Errorf("parse %s: %w", path, wantErr)
		}
		got, gotErr := readPackageJSON(path)
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(gotErr, wantErr) {
			t.Fatalf("input=%q got=%#v/%#v want=%#v/%#v", raw, got, gotErr, want, wantErr)
		}
	}
}
