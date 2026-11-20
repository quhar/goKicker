package kicker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "kucharczyk.im/goKicker/proto"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := New(dbPath)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Cleanup(func() {
		_ = s.Close()
	})
	return s
}

func addReq(name, url string) *pb.AddRequest {
	return pb.AddRequest_builder{
		Name: proto.String(name),
		Url:  proto.String(url),
	}.Build()
}

func getReq(name string) *pb.GetRequest {
	return pb.GetRequest_builder{Name: proto.String(name)}.Build()
}

func TestBuildRedirectURL(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		extraPath string
		rawQuery  string
		want      string
	}{
		{
			name:   "exact url",
			target: "https://example.com/long/path",
			want:   "https://example.com/long/path",
		},
		{
			name:      "append subpath without trailing slash",
			target:    "https://example.com/base",
			extraPath: "sub/page",
			want:      "https://example.com/base/sub/page",
		},
		{
			name:      "append subpath with trailing slash",
			target:    "https://example.com/base/",
			extraPath: "sub/page",
			want:      "https://example.com/base/sub/page",
		},
		{
			name:      "append query string to plain url",
			target:    "https://example.com/search",
			extraPath: "",
			rawQuery:  "q=hello&lang=en",
			want:      "https://example.com/search?q=hello&lang=en",
		},
		{
			name:      "merge query string with existing query",
			target:    "https://example.com/doc?id=123",
			extraPath: "",
			rawQuery:  "tab=2",
			want:      "https://example.com/doc?id=123&tab=2",
		},
		{
			name:      "empty extraPath from trailing slash does not corrupt query url",
			target:    "https://example.com/doc?id=123",
			extraPath: "",
			rawQuery:  "",
			want:      "https://example.com/doc?id=123",
		},
		{
			name:      "subpath and query string preserve fragment",
			target:    "https://example.com/base?a=1#section",
			extraPath: "child",
			rawQuery:  "b=2",
			want:      "https://example.com/base/child?a=1&b=2#section",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildRedirectURL(tc.target, tc.extraPath, tc.rawQuery)
			if err != nil {
				t.Fatalf("buildRedirectURL returned error: %v", err)
			}
			if got != tc.want {
				t.Errorf("buildRedirectURL(%q, %q, %q) = %q, want %q", tc.target, tc.extraPath, tc.rawQuery, got, tc.want)
			}
		})
	}
}

func TestServeHTTP(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()

	if _, err := s.Add(ctx, addReq("Docs", "https://docs.example.com/folder?view=grid")); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	t.Run("GET case-insensitive redirect with query merge", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://go.kucharczyk.im/DOCS/report?sort=asc", nil)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
		}
		wantLoc := "https://docs.example.com/folder/report?view=grid&sort=asc"
		if got := rec.Header().Get("Location"); got != wantLoc {
			t.Errorf("Location = %q, want %q", got, wantLoc)
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
			t.Errorf("Cache-Control = %q, want no-store", cc)
		}

		got, err := s.Get(ctx, getReq("docs"))
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if got.GetEntry().GetUseCount() != 1 {
			t.Errorf("UseCount = %d, want 1", got.GetEntry().GetUseCount())
		}
	})

	t.Run("HEAD redirects without incrementing use count", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodHead, "http://go.kucharczyk.im/docs", nil)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
		}
		got, err := s.Get(ctx, getReq("docs"))
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if got.GetEntry().GetUseCount() != 1 {
			t.Errorf("UseCount after HEAD = %d, want 1 (unchanged)", got.GetEntry().GetUseCount())
		}
	})

	t.Run("trailing slash does not corrupt query URL", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://go.kucharczyk.im/docs/", nil)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
		}
		wantLoc := "https://docs.example.com/folder?view=grid"
		if got := rec.Header().Get("Location"); got != wantLoc {
			t.Errorf("Location = %q, want %q", got, wantLoc)
		}
	})

	t.Run("non GET/HEAD returns 405", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://go.kucharczyk.im/docs", nil)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("Allow = %q, want 'GET, HEAD'", allow)
		}
	})

	t.Run("root, favicon, and unknown return 404", func(t *testing.T) {
		for _, path := range []string{"/", "/favicon.ico", "/unknown"} {
			req := httptest.NewRequest(http.MethodGet, "http://go.kucharczyk.im"+path, nil)
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want 404", path, rec.Code)
			}
		}
	})
}

func TestGRPCValidationAndCRUD(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()

	invalidAdds := []struct {
		name string
		req  *pb.AddRequest
	}{
		{"empty name", addReq("", "https://example.com")},
		{"name with slash", addReq("a/b", "https://example.com")},
		{"name with space", addReq("a b", "https://example.com")},
		{"javascript scheme", addReq("xss", "javascript:alert(1)")},
		{"ftp scheme", addReq("ftp", "ftp://example.com/file")},
		{"missing host", addReq("nohost", "https:///path")},
		{"empty url", addReq("empty", "")},
	}
	for _, tc := range invalidAdds {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.Add(ctx, tc.req); status.Code(err) != codes.InvalidArgument {
				t.Errorf("Add(%+v) code = %v, want InvalidArgument", tc.req, status.Code(err))
			}
		})
	}

	addResp, err := s.Add(ctx, addReq("  Photos ", " https://photos.example.com "))
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if addResp.GetEntry().GetName() != "photos" || addResp.GetEntry().GetUrl() != "https://photos.example.com" {
		t.Fatalf("normalized entry = %+v, want photos -> https://photos.example.com", addResp.GetEntry())
	}

	listResp, err := s.List(ctx, pb.ListRequest_builder{Prefix: proto.String("PHO")}.Build())
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(listResp.GetEntries()) != 1 || listResp.GetEntries()[0].GetName() != "photos" {
		t.Fatalf("List(PHO) = %+v, want [photos]", listResp.GetEntries())
	}

	if _, err := s.Delete(ctx, pb.DeleteRequest_builder{Name: proto.String("PHOTOS")}.Build()); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := s.Delete(ctx, pb.DeleteRequest_builder{Name: proto.String("photos")}.Build()); status.Code(err) != codes.NotFound {
		t.Errorf("second Delete code = %v, want NotFound", status.Code(err))
	}
}
