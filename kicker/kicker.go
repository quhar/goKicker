package kicker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"kucharczyk.im/goKicker/database"
	"kucharczyk.im/goKicker/database/bdb"
	pb "kucharczyk.im/goKicker/proto"
)

// Config holds server startup configuration.
type Config struct {
	DBPath   string
	HTTPAddr string
	GRPCAddr string
}

// Server serves HTTP redirects and the gRPC management API.
type Server struct {
	pb.UnimplementedKickerServer
	db database.DB
}

// New creates a new Server backed by a bbolt database at path.
func New(path string) (*Server, error) {
	db, err := bdb.New(path)
	if err != nil {
		return nil, err
	}
	return NewWithDB(db), nil
}

// NewWithDB creates a new Server using the provided database implementation.
func NewWithDB(db database.DB) *Server {
	return &Server{db: db}
}

func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func validateName(name string) error {
	if name == "" {
		return status.Error(codes.InvalidArgument, "name must not be empty")
	}
	if strings.ContainsAny(name, "/?# \t\r\n") {
		return status.Errorf(codes.InvalidArgument, "name %q contains invalid characters", name)
	}
	return nil
}

func validateURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return status.Errorf(codes.InvalidArgument, "invalid URL %q: %v", rawURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return status.Errorf(codes.InvalidArgument, "URL %q must use http or https scheme", rawURL)
	}
	if u.Host == "" {
		return status.Errorf(codes.InvalidArgument, "URL %q must include a host", rawURL)
	}
	return nil
}

func buildRedirectURL(targetURL, extraPath, rawQuery string) (string, error) {
	u, err := url.Parse(targetURL)
	if err != nil {
		return "", err
	}
	if extraPath != "" {
		cleanExtra := strings.TrimLeft(extraPath, "/")
		if cleanExtra != "" {
			u.Path = strings.TrimRight(u.Path, "/") + "/" + cleanExtra
		}
	}
	if rawQuery != "" {
		if u.RawQuery == "" {
			u.RawQuery = rawQuery
		} else {
			u.RawQuery = u.RawQuery + "&" + rawQuery
		}
	}
	return u.String(), nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t0 := time.Now()
	defer logProcTime("HTTP "+r.Method, t0)

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Processing HTTP %s request for %q", r.Method, r.URL.Path)

	for k, v := range noCacheHeaders {
		w.Header().Set(k, v)
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" || strings.EqualFold(path, "favicon.ico") {
		http.NotFound(w, r)
		return
	}

	elems := strings.SplitN(path, "/", 2)
	key := strings.ToLower(elems[0])

	var (
		e   *pb.Entry
		err error
	)
	if r.Method == http.MethodHead {
		e, err = s.db.Get(r.Context(), key)
	} else {
		e, err = s.db.GetAndRecord(r.Context(), key)
	}

	switch status.Code(err) {
	case codes.OK:
	case codes.NotFound:
		http.Error(w, "key not found", http.StatusNotFound)
		return
	default:
		log.Printf("error reading entry %q: %v", key, err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}

	var extraPath string
	if len(elems) > 1 {
		extraPath = elems[1]
	}
	ret, err := buildRedirectURL(e.GetUrl(), extraPath, r.URL.RawQuery)
	if err != nil {
		log.Printf("invalid stored URL %q for key %q: %v", e.GetUrl(), key, err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}

	log.Printf("Redirecting %q -> %q", key, ret)
	http.Redirect(w, r, ret, http.StatusFound)
}

func (s *Server) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	t0 := time.Now()
	defer logProcTime("GRPC Get", t0)
	name := normalizeName(req.GetName())
	if err := validateName(name); err != nil {
		return nil, err
	}
	log.Printf("Processing GRPC Get request for %q", name)
	ent, err := s.db.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	return pb.GetResponse_builder{
		Entry: ent,
	}.Build(), nil
}

func (s *Server) List(ctx context.Context, req *pb.ListRequest) (*pb.ListResponse, error) {
	t0 := time.Now()
	defer logProcTime("GRPC List", t0)
	prefix := normalizeName(req.GetPrefix())
	log.Printf("Processing GRPC List request (prefix=%q)", prefix)
	ents, err := s.db.List(ctx, prefix)
	if err != nil {
		return nil, err
	}
	return pb.ListResponse_builder{Entries: ents}.Build(), nil
}

func (s *Server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	t0 := time.Now()
	defer logProcTime("GRPC Add", t0)
	name := normalizeName(req.GetName())
	if err := validateName(name); err != nil {
		return nil, err
	}
	rawURL := strings.TrimSpace(req.GetUrl())
	if err := validateURL(rawURL); err != nil {
		return nil, err
	}
	log.Printf("Processing GRPC Add request for %q", name)
	ent, err := s.db.Add(ctx, pb.Entry_builder{
		Name: proto.String(name),
		Url:  proto.String(rawURL),
	}.Build())
	if err != nil {
		return nil, err
	}
	return pb.AddResponse_builder{
		Entry: ent,
	}.Build(), nil
}

func (s *Server) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	t0 := time.Now()
	defer logProcTime("GRPC Delete", t0)
	name := normalizeName(req.GetName())
	if err := validateName(name); err != nil {
		return nil, err
	}
	log.Printf("Processing GRPC Delete request for %q", name)
	if err := s.db.Delete(ctx, name); err != nil {
		return nil, err
	}
	return &pb.DeleteResponse{}, nil
}

// Close closes the underlying database.
func (s *Server) Close() error {
	return s.db.Close()
}

// Serve runs both HTTP and gRPC servers on the provided listeners until ctx is canceled
// or one of the servers exits with an error.
func (s *Server) Serve(ctx context.Context, lh, lg net.Listener) error {
	httpSrv := &http.Server{
		Handler:           s,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	grpcSrv := grpc.NewServer()
	pb.RegisterKickerServer(grpcSrv, s)

	errCh := make(chan error, 2)

	go func() {
		log.Printf("Serving HTTP on %s", lh.Addr())
		if err := httpSrv.Serve(lh); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("HTTP server error: %w", err)
			return
		}
		errCh <- nil
	}()

	go func() {
		log.Printf("Serving gRPC on %s", lg.Addr())
		if err := grpcSrv.Serve(lg); err != nil {
			errCh <- fmt.Errorf("gRPC server error: %w", err)
			return
		}
		errCh <- nil
	}()

	var serveErr error
	select {
	case <-ctx.Done():
		log.Print("Shutting down servers...")
	case serveErr = <-errCh:
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil && serveErr == nil {
		serveErr = fmt.Errorf("HTTP shutdown error: %w", err)
	}
	grpcSrv.GracefulStop()

	return serveErr
}

// Start opens the database, binds listeners, and serves until ctx is canceled.
func Start(ctx context.Context, cfg Config) error {
	s, err := New(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() {
		if err := s.Close(); err != nil {
			log.Printf("error closing database: %v", err)
		}
	}()

	lh, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen HTTP %s: %w", cfg.HTTPAddr, err)
	}

	lg, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		_ = lh.Close()
		return fmt.Errorf("listen gRPC %s: %w", cfg.GRPCAddr, err)
	}

	return s.Serve(ctx, lh, lg)
}

var noCacheHeaders = map[string]string{
	"Cache-Control":   "no-store, no-cache, private, max-age=0",
	"Pragma":          "no-cache",
	"X-Accel-Expires": "0",
}

func logProcTime(f string, t time.Time) {
	log.Printf("Finished processing %q request in %v", f, time.Since(t))
}
