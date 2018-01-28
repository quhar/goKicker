package kicker

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"kucharczyk.im/goKicker/database"
	pb "kucharczyk.im/goKicker/proto"
)

var bucket = []byte("urls")

type Server struct {
	db *database.DB
}

func New(path string) (*Server, error) {
	db, err := database.New(path)
	return &Server{db: db}, err
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Set our NoCache headers
	for k, v := range noCacheHeaders {
		w.Header().Set(k, v)
	}

	path := r.URL.Path
	if strings.HasPrefix(path, "/") {
		path = path[1:]
	}
	elems := strings.SplitN(path, "/", 2)
	key := strings.ToLower(elems[0])
	e, err := s.db.GetAndRecord(key)
	switch c := status.Code(err); c {
	case codes.OK:
	case codes.NotFound:
		http.Error(w, "key not found", 404)
		return
	default:
		log.Printf("got error while trying to read entry %q; %v", key, err)
		http.Error(w, "something went wrong", 500)
		return
	}
	v := e.GetUrl()
	if !strings.HasSuffix(v, "/") && len(elems) > 1 {
		v += "/"
	}
	ret := v + strings.Join(elems[1:], "") + r.URL.RawQuery
	log.Printf("For %q got %q", key, v)
	http.Redirect(w, r, ret, 301)
}

func (s *Server) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	ent, err := s.db.Get(req.GetName())
	if err != nil {
		return nil, err
	}
	return &pb.GetResponse{
		Entry: ent,
	}, nil
}

func (s *Server) List(ctx context.Context, req *pb.ListRequest) (*pb.ListResponse, error) {
	ents, err := s.db.List(req.GetPrefix())
	if err != nil {
		return nil, err
	}
	return &pb.ListResponse{Entries: ents}, nil
}

func (s *Server) Add(ctx context.Context, req *pb.AddRequest) (*pb.AddResponse, error) {
	ent, err := s.db.Add(&pb.Entry{
		Name: req.GetName(),
		Url:  req.GetUrl(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.AddResponse{
		Entry: ent,
	}, nil
}

func (s *Server) Close() {
	s.db.Close()
}

func Start(path string, portGRPC, portHTTP int) error {
	s, err := New(path)
	if err != nil {
		return err
	}
	defer s.Close()
	g := grpc.NewServer()
	pb.RegisterKickerServer(g, s)

	// HTTP listener
	lh, err := net.Listen("tcp", fmt.Sprintf(":%d", portHTTP))
	if err != nil {
		return err
	}
	defer lh.Close()
	// GRPC listener
	lg, err := net.Listen("tcp", fmt.Sprintf(":%d", portGRPC))
	if err != nil {
		return err
	}
	defer lg.Close()
	go func() {
		if err := g.Serve(lg); err != nil {
			log.Fatalf("failed to start GRPC listener: %v", err)
		}
	}()
	return http.Serve(lh, s)
}

var noCacheHeaders = map[string]string{
	"Cache-Control":   "no-cache, private, max-age=0",
	"Pragma":          "no-cache",
	"X-Accel-Expires": "0",
}
