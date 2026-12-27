package main

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestValues(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"empty", "from: {name: daily}", []string{}},
		{"single", "where: {right: {value: '001.20'}}", []string{"001.20"}},
		{"ordered", "where: {and: [{right: {value: 'null'}}, {right: {value: 'true'}}]}", []string{"null", "true"}},
		{"implicit number", "where: {right: {value: 42}}", nil},
		{"invalid YAML", "where: [", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := values([]byte(tc.body))
			if (err != nil) != (tc.want == nil) || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("values = %#v, %v, want %#v", got, err, tc.want)
			}
		})
	}
}

func TestParity(t *testing.T) {
	const body = "from: {name: daily}\nlimit: 5\nwhere: {op: '==', left: {field: rate}, right: {value: '001.20'}}"
	for _, tc := range []struct {
		name    string
		in      input
		problem string
	}{
		{"round trip", input{body, []string{"001.20"}, 5}, ""},
		{"limit", input{body, []string{"001.20"}, 6}, "limit changed"},
		{"mismatch", input{body, []string{"1.2"}, 5}, "Go YAML string parity failed"},
		{"malformed", input{"[", nil, 0}, "case 0:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var in, out bytes.Buffer
			if err := json.NewEncoder(&in).Encode([]input{tc.in}); err != nil {
				t.Fatal(err)
			}
			err := run(&in, &out)
			if tc.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tc.problem) || out.Len() != 0 {
					t.Fatalf("output %s, error %v", out.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var proof struct {
				Synthetic               bool
				Cases, ProviderRequests int
			}
			if err = json.NewDecoder(&out).Decode(&proof); err != nil || !proof.Synthetic || proof.Cases != 1 || proof.ProviderRequests != 0 {
				t.Fatalf("proof %+v, error %v", proof, err)
			}
		})
	}
	if err := run(strings.NewReader("["), io.Discard); err == nil {
		t.Fatal("invalid input accepted")
	}
}
