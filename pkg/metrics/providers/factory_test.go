/*
Copyright 2020 The Flux authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package providers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	flaggerv1 "github.com/fluxcd/flagger/pkg/apis/flagger/v1beta1"
)

func TestResolveTimeout(t *testing.T) {
	defaultTimeout := 5 * time.Second

	t.Run("empty timeout uses default", func(t *testing.T) {
		p := flaggerv1.MetricTemplateProvider{}
		assert.Equal(t, defaultTimeout, resolveTimeout(p, defaultTimeout))
	})

	t.Run("valid timeout is parsed", func(t *testing.T) {
		p := flaggerv1.MetricTemplateProvider{Timeout: "30s"}
		assert.Equal(t, 30*time.Second, resolveTimeout(p, defaultTimeout))
	})

	t.Run("invalid timeout string falls back to default", func(t *testing.T) {
		p := flaggerv1.MetricTemplateProvider{Timeout: "bad"}
		assert.Equal(t, defaultTimeout, resolveTimeout(p, defaultTimeout))
	})

	t.Run("zero duration falls back to default", func(t *testing.T) {
		p := flaggerv1.MetricTemplateProvider{Timeout: "0s"}
		assert.Equal(t, defaultTimeout, resolveTimeout(p, defaultTimeout))
	})

	t.Run("negative duration falls back to default", func(t *testing.T) {
		p := flaggerv1.MetricTemplateProvider{Timeout: "-5s"}
		assert.Equal(t, defaultTimeout, resolveTimeout(p, defaultTimeout))
	})

	t.Run("minutes duration is parsed", func(t *testing.T) {
		p := flaggerv1.MetricTemplateProvider{Timeout: "2m"}
		assert.Equal(t, 2*time.Minute, resolveTimeout(p, defaultTimeout))
	})
}
