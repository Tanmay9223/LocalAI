// SPDX-License-Identifier: MIT

package monitoring

import (
	"context"
	"errors"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestMetricsShutdownClosesReader(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	service := LocalAIMetricsService{Provider: sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))}
	if err := service.Shutdown(); err != nil {
		t.Fatal(err)
	}
	var data metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &data); !errors.Is(err, sdkmetric.ErrReaderShutdown) {
		t.Fatalf("expected reader shutdown, got %v", err)
	}
}
