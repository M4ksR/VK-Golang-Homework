package moviesv1

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MovieServiceClient interface {
	LoadMovies(ctx context.Context, in *LoadMoviesRequest, opts ...grpc.CallOption) (*LoadMoviesResponse, error)
	GetLastMovie(ctx context.Context, in *GetLastMovieRequest, opts ...grpc.CallOption) (*Movie, error)
}

type movieServiceClient struct{ cc grpc.ClientConnInterface }

func NewMovieServiceClient(cc grpc.ClientConnInterface) MovieServiceClient {
	return &movieServiceClient{cc}
}

type MovieServiceServer interface {
	LoadMovies(context.Context, *LoadMoviesRequest) (*LoadMoviesResponse, error)
	GetLastMovie(context.Context, *GetLastMovieRequest) (*Movie, error)
}

type UnimplementedMovieServiceServer struct{}

const MovieService_LoadMovies_FullMethodName = "/movies.v1.MovieService/LoadMovies"

func (c *movieServiceClient) LoadMovies(ctx context.Context, in *LoadMoviesRequest, opts ...grpc.CallOption) (*LoadMoviesResponse, error) {
	out := new(LoadMoviesResponse)
	err := c.cc.Invoke(ctx, MovieService_LoadMovies_FullMethodName, in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (UnimplementedMovieServiceServer) LoadMovies(context.Context, *LoadMoviesRequest) (*LoadMoviesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method LoadMovies not implemented")
}

func _MovieService_LoadMovies_Handler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	in := new(LoadMoviesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(MovieServiceServer).LoadMovies(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: MovieService_LoadMovies_FullMethodName}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(MovieServiceServer).LoadMovies(ctx, req.(*LoadMoviesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

const MovieService_GetLastMovie_FullMethodName = "/movies.v1.MovieService/GetLastMovie"

func (c *movieServiceClient) GetLastMovie(ctx context.Context, in *GetLastMovieRequest, opts ...grpc.CallOption) (*Movie, error) {
	out := new(Movie)
	err := c.cc.Invoke(ctx, MovieService_GetLastMovie_FullMethodName, in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (UnimplementedMovieServiceServer) GetLastMovie(context.Context, *GetLastMovieRequest) (*Movie, error) {
	return nil, status.Error(codes.Unimplemented, "method GetLastMovie not implemented")
}

func _MovieService_GetLastMovie_Handler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	in := new(GetLastMovieRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(MovieServiceServer).GetLastMovie(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: MovieService_GetLastMovie_FullMethodName}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(MovieServiceServer).GetLastMovie(ctx, req.(*GetLastMovieRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func RegisterMovieServiceServer(s grpc.ServiceRegistrar, srv MovieServiceServer) {
	s.RegisterService(&MovieService_ServiceDesc, srv)
}

var MovieService_ServiceDesc = grpc.ServiceDesc{ServiceName: "movies.v1.MovieService", HandlerType: (*MovieServiceServer)(nil), Methods: []grpc.MethodDesc{{MethodName: "LoadMovies", Handler: _MovieService_LoadMovies_Handler}, {MethodName: "GetLastMovie", Handler: _MovieService_GetLastMovie_Handler}}, Metadata: "movie.proto"}
