package moviesv1

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/runtime/protoimpl"
	"reflect"
	"sync"
)

var File_movie_proto protoreflect.FileDescriptor
var msgTypes = make([]protoimpl.MessageInfo, 5)

type Movie struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
	Id            int64  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Title         string `protobuf:"bytes,2,opt,name=title,proto3" json:"title,omitempty"`
	Year          int32  `protobuf:"varint,3,opt,name=year,proto3" json:"year,omitempty"`
	Director      string `protobuf:"bytes,4,opt,name=director,proto3" json:"director,omitempty"`
}

func (x *Movie) Reset() {
	*x = Movie{}
	if protoimpl.UnsafeEnabled {
		protoimpl.X.MessageStateOf(protoimpl.Pointer(x)).StoreMessageInfo(&msgTypes[0])
	}
}

func (x *Movie) String() string { return protoimpl.X.MessageStringOf(x) }
func (*Movie) ProtoMessage()    {}
func (x *Movie) ProtoReflect() protoreflect.Message {
	mi := &msgTypes[0]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Movie) Descriptor() ([]byte, []int) { return rawDescGZIP(), []int{0} }
func (x *Movie) GetId() int64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *Movie) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *Movie) GetYear() int32 {
	if x != nil {
		return x.Year
	}
	return 0
}

func (x *Movie) GetDirector() string {
	if x != nil {
		return x.Director
	}
	return ""
}

type LoadMoviesRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
	From          int64 `protobuf:"varint,1,opt,name=from,proto3" json:"from,omitempty"`
	To            int64 `protobuf:"varint,2,opt,name=to,proto3" json:"to,omitempty"`
}

func (x *LoadMoviesRequest) Reset() {
	*x = LoadMoviesRequest{}
	if protoimpl.UnsafeEnabled {
		protoimpl.X.MessageStateOf(protoimpl.Pointer(x)).StoreMessageInfo(&msgTypes[1])
	}
}

func (x *LoadMoviesRequest) String() string { return protoimpl.X.MessageStringOf(x) }
func (*LoadMoviesRequest) ProtoMessage()    {}
func (x *LoadMoviesRequest) ProtoReflect() protoreflect.Message {
	mi := &msgTypes[1]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*LoadMoviesRequest) Descriptor() ([]byte, []int) { return rawDescGZIP(), []int{1} }
func (x *LoadMoviesRequest) GetFrom() int64 {
	if x != nil {
		return x.From
	}
	return 0
}

func (x *LoadMoviesRequest) GetTo() int64 {
	if x != nil {
		return x.To
	}
	return 0
}

type LoadFailure struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
	Id            int64  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Message       string `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
}

func (x *LoadFailure) Reset() {
	*x = LoadFailure{}
	if protoimpl.UnsafeEnabled {
		protoimpl.X.MessageStateOf(protoimpl.Pointer(x)).StoreMessageInfo(&msgTypes[2])
	}
}

func (x *LoadFailure) String() string { return protoimpl.X.MessageStringOf(x) }
func (*LoadFailure) ProtoMessage()    {}
func (x *LoadFailure) ProtoReflect() protoreflect.Message {
	mi := &msgTypes[2]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*LoadFailure) Descriptor() ([]byte, []int) { return rawDescGZIP(), []int{2} }
func (x *LoadFailure) GetId() int64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *LoadFailure) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

type LoadMoviesResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
	Movies        []*Movie       `protobuf:"bytes,1,rep,name=movies,proto3" json:"movies,omitempty"`
	Failures      []*LoadFailure `protobuf:"bytes,2,rep,name=failures,proto3" json:"failures,omitempty"`
}

func (x *LoadMoviesResponse) Reset() {
	*x = LoadMoviesResponse{}
	if protoimpl.UnsafeEnabled {
		protoimpl.X.MessageStateOf(protoimpl.Pointer(x)).StoreMessageInfo(&msgTypes[3])
	}
}

func (x *LoadMoviesResponse) String() string { return protoimpl.X.MessageStringOf(x) }
func (*LoadMoviesResponse) ProtoMessage()    {}
func (x *LoadMoviesResponse) ProtoReflect() protoreflect.Message {
	mi := &msgTypes[3]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*LoadMoviesResponse) Descriptor() ([]byte, []int) { return rawDescGZIP(), []int{3} }
func (x *LoadMoviesResponse) GetMovies() []*Movie {
	if x != nil {
		return x.Movies
	}
	return nil
}

func (x *LoadMoviesResponse) GetFailures() []*LoadFailure {
	if x != nil {
		return x.Failures
	}
	return nil
}

type GetLastMovieRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
}

func (x *GetLastMovieRequest) Reset() {
	*x = GetLastMovieRequest{}
	if protoimpl.UnsafeEnabled {
		protoimpl.X.MessageStateOf(protoimpl.Pointer(x)).StoreMessageInfo(&msgTypes[4])
	}
}

func (x *GetLastMovieRequest) String() string { return protoimpl.X.MessageStringOf(x) }
func (*GetLastMovieRequest) ProtoMessage()    {}
func (x *GetLastMovieRequest) ProtoReflect() protoreflect.Message {
	mi := &msgTypes[4]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetLastMovieRequest) Descriptor() ([]byte, []int) { return rawDescGZIP(), []int{4} }

var rawDesc = []byte{10, 11, 109, 111, 118, 105, 101, 46, 112, 114, 111, 116, 111, 18, 9, 109, 111, 118, 105, 101, 115, 46, 118, 49, 34, 93, 10, 5, 77, 111, 118, 105, 101, 18, 14, 10, 2, 105, 100, 24, 1, 32, 1, 40, 3, 82, 2, 105, 100, 18, 20, 10, 5, 116, 105, 116, 108, 101, 24, 2, 32, 1, 40, 9, 82, 5, 116, 105, 116, 108, 101, 18, 18, 10, 4, 121, 101, 97, 114, 24, 3, 32, 1, 40, 5, 82, 4, 121, 101, 97, 114, 18, 26, 10, 8, 100, 105, 114, 101, 99, 116, 111, 114, 24, 4, 32, 1, 40, 9, 82, 8, 100, 105, 114, 101, 99, 116, 111, 114, 34, 55, 10, 17, 76, 111, 97, 100, 77, 111, 118, 105, 101, 115, 82, 101, 113, 117, 101, 115, 116, 18, 18, 10, 4, 102, 114, 111, 109, 24, 1, 32, 1, 40, 3, 82, 4, 102, 114, 111, 109, 18, 14, 10, 2, 116, 111, 24, 2, 32, 1, 40, 3, 82, 2, 116, 111, 34, 55, 10, 11, 76, 111, 97, 100, 70, 97, 105, 108, 117, 114, 101, 18, 14, 10, 2, 105, 100, 24, 1, 32, 1, 40, 3, 82, 2, 105, 100, 18, 24, 10, 7, 109, 101, 115, 115, 97, 103, 101, 24, 2, 32, 1, 40, 9, 82, 7, 109, 101, 115, 115, 97, 103, 101, 34, 114, 10, 18, 76, 111, 97, 100, 77, 111, 118, 105, 101, 115, 82, 101, 115, 112, 111, 110, 115, 101, 18, 40, 10, 6, 109, 111, 118, 105, 101, 115, 24, 1, 32, 3, 40, 11, 50, 16, 46, 109, 111, 118, 105, 101, 115, 46, 118, 49, 46, 77, 111, 118, 105, 101, 82, 6, 109, 111, 118, 105, 101, 115, 18, 50, 10, 8, 102, 97, 105, 108, 117, 114, 101, 115, 24, 2, 32, 3, 40, 11, 50, 22, 46, 109, 111, 118, 105, 101, 115, 46, 118, 49, 46, 76, 111, 97, 100, 70, 97, 105, 108, 117, 114, 101, 82, 8, 102, 97, 105, 108, 117, 114, 101, 115, 34, 21, 10, 19, 71, 101, 116, 76, 97, 115, 116, 77, 111, 118, 105, 101, 82, 101, 113, 117, 101, 115, 116, 50, 155, 1, 10, 12, 77, 111, 118, 105, 101, 83, 101, 114, 118, 105, 99, 101, 18, 73, 10, 10, 76, 111, 97, 100, 77, 111, 118, 105, 101, 115, 18, 28, 46, 109, 111, 118, 105, 101, 115, 46, 118, 49, 46, 76, 111, 97, 100, 77, 111, 118, 105, 101, 115, 82, 101, 113, 117, 101, 115, 116, 26, 29, 46, 109, 111, 118, 105, 101, 115, 46, 118, 49, 46, 76, 111, 97, 100, 77, 111, 118, 105, 101, 115, 82, 101, 115, 112, 111, 110, 115, 101, 18, 64, 10, 12, 71, 101, 116, 76, 97, 115, 116, 77, 111, 118, 105, 101, 18, 30, 46, 109, 111, 118, 105, 101, 115, 46, 118, 49, 46, 71, 101, 116, 76, 97, 115, 116, 77, 111, 118, 105, 101, 82, 101, 113, 117, 101, 115, 116, 26, 16, 46, 109, 111, 118, 105, 101, 115, 46, 118, 49, 46, 77, 111, 118, 105, 101, 66, 52, 90, 50, 77, 52, 107, 115, 82, 47, 86, 75, 45, 71, 111, 108, 97, 110, 103, 45, 72, 111, 109, 101, 119, 111, 114, 107, 46, 103, 105, 116, 47, 103, 101, 110, 47, 109, 111, 118, 105, 101, 115, 118, 49, 59, 109, 111, 118, 105, 101, 115, 118, 49, 98, 6, 112, 114, 111, 116, 111, 51}
var rawDescOnce sync.Once
var rawDescData = rawDesc

func rawDescGZIP() []byte {
	rawDescOnce.Do(func() { rawDescData = protoimpl.X.CompressGZIP(rawDescData) })
	return rawDescData
}

func init() {
	type x struct{}
	if !protoimpl.UnsafeEnabled {
		msgTypes[0].Exporter = func(v any, i int) any {
			x := v.(*Movie)
			switch i {
			case 0:
				return &x.state
			case 1:
				return &x.sizeCache
			case 2:
				return &x.unknownFields
			default:
				return nil
			}
		}
		msgTypes[1].Exporter = func(v any, i int) any {
			x := v.(*LoadMoviesRequest)
			switch i {
			case 0:
				return &x.state
			case 1:
				return &x.sizeCache
			case 2:
				return &x.unknownFields
			default:
				return nil
			}
		}
		msgTypes[2].Exporter = func(v any, i int) any {
			x := v.(*LoadFailure)
			switch i {
			case 0:
				return &x.state
			case 1:
				return &x.sizeCache
			case 2:
				return &x.unknownFields
			default:
				return nil
			}
		}
		msgTypes[3].Exporter = func(v any, i int) any {
			x := v.(*LoadMoviesResponse)
			switch i {
			case 0:
				return &x.state
			case 1:
				return &x.sizeCache
			case 2:
				return &x.unknownFields
			default:
				return nil
			}
		}
		msgTypes[4].Exporter = func(v any, i int) any {
			x := v.(*GetLastMovieRequest)
			switch i {
			case 0:
				return &x.state
			case 1:
				return &x.sizeCache
			case 2:
				return &x.unknownFields
			default:
				return nil
			}
		}
	}
	out := protoimpl.TypeBuilder{File: protoimpl.DescBuilder{GoPackagePath: reflect.TypeOf(x{}).PkgPath(), RawDescriptor: rawDesc, NumMessages: 5, NumServices: 1}, GoTypes: []any{(*Movie)(nil), (*LoadMoviesRequest)(nil), (*LoadFailure)(nil), (*LoadMoviesResponse)(nil), (*GetLastMovieRequest)(nil)}, DependencyIndexes: []int32{0, 2, 1, 4, 3, 0, 4, 2, 2, 2, 0}, MessageInfos: msgTypes}.Build()
	File_movie_proto = out.File
}
