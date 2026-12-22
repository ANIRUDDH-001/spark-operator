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

package util

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AddDefaultMetadata adds the default labels and annotations whose keys are not yet set on meta.
func AddDefaultMetadata(meta *metav1.ObjectMeta, defaultLabels, defaultAnnotations map[string]string) {
	meta.Labels = addMissing(meta.Labels, defaultLabels)
	meta.Annotations = addMissing(meta.Annotations, defaultAnnotations)
}

// PodTemplateWithDefaults returns a copy of template with the default labels and annotations
// added for keys it does not set. Without defaults, template is returned unchanged.
//
// A nil template becomes one with a single container named containerName: Spark fails to load a
// pod template that has no container.
func PodTemplateWithDefaults(template *corev1.PodTemplateSpec, containerName string, defaultLabels, defaultAnnotations map[string]string) *corev1.PodTemplateSpec {
	if len(defaultLabels) == 0 && len(defaultAnnotations) == 0 {
		return template
	}
	if template == nil {
		template = &corev1.PodTemplateSpec{
			Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: containerName}}},
		}
	} else {
		template = template.DeepCopy()
	}
	AddDefaultMetadata(&template.ObjectMeta, defaultLabels, defaultAnnotations)
	return template
}

// addMissing adds the entries of defaults whose keys are not in values, and returns values.
func addMissing(values, defaults map[string]string) map[string]string {
	if len(defaults) == 0 {
		return values
	}
	if values == nil {
		values = make(map[string]string, len(defaults))
	}
	for k, v := range defaults {
		if _, exists := values[k]; !exists {
			values[k] = v
		}
	}
	return values
}

// without returns the entries of defaults whose keys are not in overrides.
func without(defaults, overrides map[string]string) map[string]string {
	kept := make(map[string]string, len(defaults))
	for k, v := range defaults {
		if _, exists := overrides[k]; !exists {
			kept[k] = v
		}
	}
	return kept
}
