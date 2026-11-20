package kicker_test

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"

	"kucharczyk.im/goKicker/kicker"
	pb "kucharczyk.im/goKicker/proto"
)

func startIntegrationServer(t *testing.T, dbPath string) (httpBaseURL string, client pb.KickerClient, shutdown func()) {
	t.Helper()

	srv, err := kicker.New(dbPath)
	if err != nil {
		t.Fatalf("kicker.New failed: %v", err)
	}

	lh, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = srv.Close()
		t.Fatalf("listen HTTP failed: %v", err)
	}
	lg, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = lh.Close()
		_ = srv.Close()
		t.Fatalf("listen gRPC failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- srv.Serve(ctx, lh, lg)
	}()

	conn, err := grpc.NewClient(lg.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		cancel()
		<-done
		_ = srv.Close()
		t.Fatalf("grpc.NewClient failed: %v", err)
	}

	stopped := false
	shutdown = func() {
		if stopped {
			return
		}
		stopped = true
		_ = conn.Close()
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Server.Serve returned error: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("timed out waiting for server shutdown")
		}
		if err := srv.Close(); err != nil {
			t.Errorf("Server.Close returned error: %v", err)
		}
	}
	t.Cleanup(shutdown)

	return "http://" + lh.Addr().String(), pb.NewKickerClient(conn), shutdown
}

func TestEndToEndRedirectAndGRPC(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "integration.db")
	httpBase, client, shutdown := startIntegrationServer(t, dbPath)

	httpClient := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Add links via gRPC.
	if _, err := client.Add(ctx, pb.AddRequest_builder{
		Name: proto.String("Calendar"),
		Url:  proto.String("https://calendar.google.com/calendar/u/0?mode=week"),
	}.Build()); err != nil {
		t.Fatalf("gRPC Add(Calendar) failed: %v", err)
	}
	if _, err := client.Add(ctx, pb.AddRequest_builder{
		Name: proto.String("cal-kids"),
		Url:  proto.String("https://calendar.google.com/kids"),
	}.Build()); err != nil {
		t.Fatalf("gRPC Add(cal-kids) failed: %v", err)
	}

	// 2. List with prefix via gRPC.
	listResp, err := client.List(ctx, pb.ListRequest_builder{Prefix: proto.String("cal")}.Build())
	if err != nil {
		t.Fatalf("gRPC List failed: %v", err)
	}
	if len(listResp.GetEntries()) != 2 {
		t.Fatalf("List(cal) returned %d entries, want 2", len(listResp.GetEntries()))
	}

	// 3. Follow redirect over real HTTP (with extra query param & mixed case).
	resp, err := httpClient.Get(httpBase + "/CALENDAR?tz=UTC")
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusFound {
		t.Fatalf("HTTP status = %d, want 302", resp.StatusCode)
	}
	wantLoc := "https://calendar.google.com/calendar/u/0?mode=week&tz=UTC"
	if gotLoc := resp.Header.Get("Location"); gotLoc != wantLoc {
		t.Errorf("Location = %q, want %q", gotLoc, wantLoc)
	}

	// 4. Verify UseCount incremented.
	getResp, err := client.Get(ctx, pb.GetRequest_builder{Name: proto.String("calendar")}.Build())
	if err != nil {
		t.Fatalf("gRPC Get failed: %v", err)
	}
	if getResp.GetEntry().GetUseCount() != 1 {
		t.Errorf("UseCount = %d, want 1", getResp.GetEntry().GetUseCount())
	}

	// 5. Restart server on the same DB file and verify persistence.
	shutdown()

	httpBase2, client2, _ := startIntegrationServer(t, dbPath)

	resp2, err := httpClient.Get(httpBase2 + "/calendar")
	if err != nil {
		t.Fatalf("HTTP GET after restart failed: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusFound {
		t.Fatalf("HTTP status after restart = %d, want 302", resp2.StatusCode)
	}

	getResp2, err := client2.Get(ctx, pb.GetRequest_builder{Name: proto.String("calendar")}.Build())
	if err != nil {
		t.Fatalf("gRPC Get after restart failed: %v", err)
	}
	if getResp2.GetEntry().GetUseCount() != 2 {
		t.Errorf("UseCount after restart = %d, want 2", getResp2.GetEntry().GetUseCount())
	}

	// 6. Delete via gRPC and verify HTTP returns 404.
	if _, err := client2.Delete(ctx, pb.DeleteRequest_builder{Name: proto.String("calendar")}.Build()); err != nil {
		t.Fatalf("gRPC Delete failed: %v", err)
	}
	resp3, err := httpClient.Get(httpBase2 + "/calendar")
	if err != nil {
		t.Fatalf("HTTP GET after delete failed: %v", err)
	}
	resp3.Body.Close()
	if resp3.StatusCode != http.StatusNotFound {
		t.Errorf("HTTP status after delete = %d, want 404", resp3.StatusCode)
	}
}
