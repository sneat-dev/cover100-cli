package tscov

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

func TestJSONCompatibilityIstanbulInputAndErrors(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "fixture.ts")
	valid := fmt.Sprintf(`{%q:{"PATH":%q,"l":{"1":0,"1":2,"2":0},"f":null,"branchMap":null}}`, path, path)
	for _, raw := range []string{"", `null`, `{}`, `[]`, `false`, valid, `{"x":{"l":{"1":1.5}}}`, `{"x":{"s":{"0":9223372036854775808}}}`, `{"x":{"path":42}}`, `{} {}`, `{"x": }`, `{"x":`, "{\"x\":{\"path\":\"\xff\"}}"} {
		var legacy map[string]istanbulFile
		wantErr := json.Unmarshal([]byte(raw), &legacy)
		got, warnings, gotErr := ParseIstanbul([]byte(raw), root)
		if !reflect.DeepEqual(gotErr, wantErr) {
			t.Fatalf("input=%q got error=%#v want=%#v", raw, gotErr, wantErr)
		}
		if raw == valid && (len(got) != 1 || got[0].Path != "fixture.ts" || got[0].Lines.Covered != 1 || got[0].Lines.Total != 2 || got[0].FunctionList != nil || len(warnings) != 0) {
			t.Fatalf("legacy duplicate/case/nil metrics changed: %#v warnings=%#v", got, warnings)
		}
	}
}
