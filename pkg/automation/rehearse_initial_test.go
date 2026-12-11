// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package automation

import (
	"bufio"
	"os"
	"reflect"
	"testing"

	"ItsBagelBot/pkg/codec"
)

type scenarioGolden struct {
	Name    string `json:"name"`
	Samples struct {
		ResubMessage string `json:"resubMessage"`
		StreamTitle  string `json:"streamTitle"`
	} `json:"samples"`
	Definition Definition       `json:"definition"`
	Scenario   codec.RawMessage `json:"scenario"`
}

func readScenarioGoldens(t *testing.T) []scenarioGolden {
	file, err := os.Open("testdata/initial_scenarios.golden.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []scenarioGolden
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var c scenarioGolden
		if err := codec.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, c)
	}
	if len(cases) == 0 {
		t.Fatal("empty golden")
	}
	return cases
}

func TestInitialScenarioMatchesTheEditorDefaults(t *testing.T) {
	for _, c := range readScenarioGoldens(t) {
		t.Run(c.Name, func(t *testing.T) {
			var want Scenario
			if err := codec.UnmarshalStrict(c.Scenario, &want); err != nil {
				t.Fatal(err)
			}
			got := InitialScenario(c.Definition, SampleText{ResubMessage: c.Samples.ResubMessage, StreamTitle: c.Samples.StreamTitle})
			if !reflect.DeepEqual(got, want) {
				gotJSON, _ := codec.Marshal(got)
				t.Fatalf("got  %s\nwant %s", gotJSON, c.Scenario)
			}
		})
	}
}
