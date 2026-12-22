/*
Copyright 2026 The Kubeflow authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDefaultPodMetadata(t *testing.T) {
	valid := map[string]map[string]string{
		"":     nil,
		"null": {},
		"{}":   {},
		`{"team":"data","example.com/env":"prod"}`: {"team": "data", "example.com/env": "prod"},
	}
	for value, want := range valid {
		got, err := parseDefaultPodLabels(value)
		require.NoError(t, err, value)
		assert.Equal(t, want, got, value)

		got, err = parseDefaultPodAnnotations(value)
		require.NoError(t, err, value)
		assert.Equal(t, want, got, value)
	}

	for value, message := range map[string]string{
		`{"team":`:                             "failed to parse",
		`["team"]`:                             "failed to parse",
		`{"team":1}`:                           "failed to parse",
		`{"team":null}`:                        `value of "team" is null`,
		`{"sparkoperator.k8s.io/app-name":""}`: "reserved by the operator",
		`{"not a key":"x"}`:                    "name part must consist of",
	} {
		_, err := parseDefaultPodLabels(value)
		require.ErrorContains(t, err, message, value)
		_, err = parseDefaultPodAnnotations(value)
		require.ErrorContains(t, err, message, value)
	}
}

func TestParseDefaultPodLabelsOnly(t *testing.T) {
	for _, key := range []string{
		"spark-role", "spark-app-selector", "spark-app-name", "spark-version", "spark-exec-id", "spark-exec-resourceprofile-id",
	} {
		_, err := parseDefaultPodLabels(`{"` + key + `":"x"}`)
		require.ErrorContains(t, err, "reserved by Spark", key)
	}

	// A value with spaces is valid for an annotation, but not for a label.
	_, err := parseDefaultPodLabels(`{"note":"owner: team-a"}`)
	require.Error(t, err)
	got, err := parseDefaultPodAnnotations(`{"note":"owner: team-a"}`)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"note": "owner: team-a"}, got)
}
