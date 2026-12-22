// SPDX-License-Identifier: MIT

package sse

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

func TestShutdownClosesIdleFeedAndDrainsOrdinaryRequests(t *testing.T) {
	e := echo.New()
	events := make(chan int)
	e.GET("/events", func(c echo.Context) error {
		return Events(c, events, time.Minute, func(v int) (string, any) { return "event", v })
	})
	release := make(chan struct{})
	e.GET("/work", func(c echo.Context) error {
		c.Response().WriteHeader(http.StatusOK)
		c.Response().Flush()
		select {
		case <-c.Request().Context().Done():
			return nil
		case <-release:
			return c.String(http.StatusOK, "finished")
		}
	})
	srv := httptest.NewUnstartedServer(e)
	DrainOnShutdown(srv.Config)
	srv.Start()
	defer srv.Close()
	defer close(events)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	get := func(path string) io.ReadCloser {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.Body
	}
	feed := get("/events")
	defer feed.Close()
	work := get("/work")
	defer work.Close()
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Config.Shutdown(ctx) }()
	if _, err := io.ReadAll(feed); err != nil {
		t.Fatalf("idle feed held shutdown open: %v", err)
	}
	close(release)
	if body, err := io.ReadAll(work); err != nil || string(body) != "finished" {
		t.Fatalf("ordinary response %q, err %v", body, err)
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
}
