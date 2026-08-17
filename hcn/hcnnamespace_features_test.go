//go:build windows

package hcn

import (
	"reflect"
	"testing"
)

func TestDecodeFeatures(t *testing.T) {
	testCases := []struct {
		name     string
		value    string
		expected map[string]Feature
		wantErr  bool
	}{
		{
			name:  "enabled",
			value: `{"CiliumOnWindows":{"isEnabled":true}}`,
			expected: map[string]Feature{
				CiliumOnWindowsFeature: {IsEnabled: true},
			},
		},
		{
			name:  "disabled",
			value: `{"CiliumOnWindows":{"isEnabled":false}}`,
			expected: map[string]Feature{
				CiliumOnWindowsFeature: {IsEnabled: false},
			},
		},
		{
			name:     "missing",
			value:    `{}`,
			expected: map[string]Feature{},
		},
		{
			name:  "multiple features",
			value: `{"CiliumOnWindows":{"isEnabled":true},"OtherFeature":{"isEnabled":false}}`,
			expected: map[string]Feature{
				CiliumOnWindowsFeature: {IsEnabled: true},
				"OtherFeature":         {IsEnabled: false},
			},
		},
		{
			name:    "malformed",
			value:   `{"CiliumOnWindows":`,
			wantErr: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			features, err := decodeFeatures(testCase.value)
			if testCase.wantErr {
				if err == nil {
					t.Fatal("decodeFeatures should have failed")
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeFeatures failed: %v", err)
			}
			if !reflect.DeepEqual(features, testCase.expected) {
				t.Fatalf("features expected: %#v, got: %#v", testCase.expected, features)
			}
		})
	}
}
