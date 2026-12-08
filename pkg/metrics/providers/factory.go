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
	"time"

	flaggerv1 "github.com/fluxcd/flagger/pkg/apis/flagger/v1beta1"
	"go.uber.org/zap"
	rest "k8s.io/client-go/rest"
)

type Factory struct {
	logger *zap.SugaredLogger
}

func NewFactory(logger *zap.SugaredLogger) *Factory {
	return &Factory{
		logger: logger,
	}
}

// resolveTimeout parses provider.Timeout if set, otherwise returns defaultTimeout.
func resolveTimeout(provider flaggerv1.MetricTemplateProvider, defaultTimeout time.Duration) time.Duration {
	if provider.Timeout == "" {
		return defaultTimeout
	}
	d, err := time.ParseDuration(provider.Timeout)
	if err != nil || d <= 0 {
		return defaultTimeout
	}
	return d
}

func (factory Factory) Provider(metricInterval string, provider flaggerv1.MetricTemplateProvider, credentials map[string][]byte, config *rest.Config) (Interface, error) {
	switch provider.Type {
	case "prometheus":
		return NewPrometheusProvider(provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "datadog":
		return NewDatadogProvider(metricInterval, provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "externalmetrics":
		return NewExternalMetricsProvider(provider, credentials, config, resolveTimeout(provider, 5*time.Second))
	case "cloudwatch":
		return NewCloudWatchProvider(metricInterval, provider, resolveTimeout(provider, 5*time.Second))
	case "newrelic":
		return NewNewRelicProvider(metricInterval, provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "graphite":
		return NewGraphiteProvider(provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "stackdriver":
		return NewStackDriverProvider(provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "influxdb":
		return NewInfluxdbProvider(provider, credentials, resolveTimeout(provider, 15*time.Second))
	case "dynatrace":
		return NewDynatraceProvider(metricInterval, provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "keptn":
		return NewKeptnProvider(config, resolveTimeout(provider, 10*time.Second))
	case "splunk":
		return NewSplunkProvider(metricInterval, provider, credentials, resolveTimeout(provider, 5*time.Second))
	case "azuremonitor":
		return NewAzureMonitorProvider(provider, credentials, resolveTimeout(provider, 5*time.Second))
	default:
		factory.logger.Warnf("unknown metrics provider '%s', using prometheus", provider.Type)
		return NewPrometheusProvider(provider, credentials, resolveTimeout(provider, 5*time.Second))
	}
}
