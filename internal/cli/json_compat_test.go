package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/sneat-dev/cover100-cli/internal/model"
	"github.com/spf13/cobra"
)

type compatJSONWriter struct {
	bytes.Buffer
	writes int
	err    error
	short  bool
}

func (w *compatJSONWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.err != nil {
		return 0, w.err
	}
	if w.short {
		return 0, nil
	}
	return w.Buffer.Write(p)
}

type compatCustomJSON struct{}

func (compatCustomJSON) MarshalJSON() ([]byte, error) {
	return []byte(` {"z":"<>&", "a": -0} `), nil
}

func TestJSONCompatibilityReportIndentAndBytes(t *testing.T) {
	zero, no := 0, false
	values := []any{nil, []any(nil), []any{}, map[string]any{"z": nil, "a": "<>&\u2028\u2029雪\xff"},
		model.Report{}, model.Report{GeneratedAt: "2026-10-01T10:00:00Z", Metrics: []string{}, Languages: []string{"go"}, Tree: &model.Node{Type: model.TypeRoot, Children: []*model.Node{{Name: "<>&\u2028\u2029雪\xff", Language: nil, Line: &zero, Covered: &no}}}},
		struct {
			Empty []int           `json:"empty,omitempty"`
			Raw   json.RawMessage `json:"raw"`
			Num   json.Number     `json:"num"`
		}{Raw: json.RawMessage(` {"b":1,"b":null} `), Num: "9007199254740993"},
		compatCustomJSON{}, math.Inf(1), make(chan int), json.RawMessage(`{"broken":`)}
	for _, value := range values {
		for _, format := range [][2]string{{"", "  "}, {"", ""}, {"prefix> ", "--"}, {"\t", ""}, {"\n>", "\n-"}} {
			want, wantErr := json.MarshalIndent(value, format[0], format[1])
			got, gotErr := marshalReport(value, format[0], format[1])
			if !bytes.Equal(got, want) || reflect.TypeOf(gotErr) != reflect.TypeOf(wantErr) || compatErrorText(gotErr) != compatErrorText(wantErr) {
				t.Fatalf("%T prefix=%q indent=%q got=%q/%v want=%q/%v", value, format[0], format[1], got, gotErr, want, wantErr)
			}
		}
	}
}

func compatErrorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestJSONCompatibilitySummaryFramingAndWriterErrors(t *testing.T) {
	failure := errors.New("fixture writer failed")
	for _, sum := range []summary{{}, {Tool: "<>&\u2028\u2029雪\xff", Languages: []string{}, Metrics: []metricSummary{{Metric: "lines", Covered: 0, Total: 3}}, Warnings: []string{}}} {
		for _, state := range []struct {
			err   error
			short bool
		}{{}, {err: failure}, {short: true}} {
			old, current := &compatJSONWriter{err: state.err, short: state.short}, &compatJSONWriter{err: state.err, short: state.short}
			enc := json.NewEncoder(old)
			enc.SetIndent("", "  ")
			wantErr := enc.Encode(sum)
			cmd := &cobra.Command{}
			cmd.SetOut(current)
			gotErr := encodeSummary(cmd, sum)
			if !bytes.Equal(old.Bytes(), current.Bytes()) || old.writes != current.writes || (gotErr == nil) != (wantErr == nil) || errors.Is(gotErr, failure) != errors.Is(wantErr, failure) {
				t.Fatalf("bytes=%q/%q writes=%d/%d errors=%v/%v", current.Bytes(), old.Bytes(), current.writes, old.writes, gotErr, wantErr)
			}
		}
	}
	// Non-finite summaries fail before even calling the writer.
	out := &compatJSONWriter{}
	cmd := &cobra.Command{}
	cmd.SetOut(out)
	if err := encodeSummary(cmd, summary{Metrics: []metricSummary{{Percent: math.Inf(1)}}}); err == nil || out.writes != 0 {
		t.Fatalf("serialization error=%v writes=%d", err, out.writes)
	}
}
