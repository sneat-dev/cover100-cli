package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func TestJSONCompatibilityEmbeddedBytesAndAcceptance(t *testing.T) {
	for _, raw := range []string{"", `null`, `{}`, `[]`, `false`, `{"n":9007199254740993,"n":0,"x":"</script><>&\u2028\ud800"}`, "{\"x\":\"\xff\u2028\u2029\"}\n", `{"x":1e999}`, `{} {}`, `{"x": }`, `{"x":`, "{}\v"} {
		var probe map[string]any
		wantErr := json.Unmarshal([]byte(raw), &probe)
		var want []byte
		if wantErr != nil {
			wantErr = fmt.Errorf("report is not valid JSON: %w", wantErr)
		} else {
			want = bytes.ReplaceAll([]byte(raw), []byte("</"), []byte(`<\/`))
		}
		got, gotErr := embedJSON([]byte(raw))
		if !bytes.Equal(got, want) || !reflect.DeepEqual(gotErr, wantErr) {
			t.Fatalf("input=%q got=%q/%#v want=%q/%#v", raw, got, gotErr, want, wantErr)
		}
	}
}
