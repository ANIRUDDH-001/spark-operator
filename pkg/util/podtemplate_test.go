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

package util_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubeflow/spark-operator/v2/pkg/util"
)

func TestPodTemplateWithDefaultsDoesNotModifyTemplate(t *testing.T) {
	template := &corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"team": "a"}}}
	before := template.DeepCopy()

	got := util.PodTemplateWithDefaults(template, "main", map[string]string{"team": "default", "env": "prod"}, map[string]string{"note": "x"})
	assert.Equal(t, map[string]string{"team": "a", "env": "prod"}, got.Labels)
	assert.Equal(t, map[string]string{"note": "x"}, got.Annotations)
	assert.Equal(t, before, template)

	assert.Same(t, template, util.PodTemplateWithDefaults(template, "main", nil, nil))
}
