package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/structpb"
)

func writeInputDescriptor(t *testing.T, work string) {
	t.Helper()
	optional := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL
	fields := []*descriptorpb.FieldDescriptorProto{}
	for index, field := range []struct {
		name     string
		kind     descriptorpb.FieldDescriptorProto_Type
		typeName string
	}{
		{"token", descriptorpb.FieldDescriptorProto_TYPE_STRING, ""},
		{"display_name", descriptorpb.FieldDescriptorProto_TYPE_STRING, ""},
		{"offset", descriptorpb.FieldDescriptorProto_TYPE_INT64, ""},
		{"enabled", descriptorpb.FieldDescriptorProto_TYPE_BOOL, ""},
		{"value", descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, ".google.protobuf.Value"},
	} {
		f := &descriptorpb.FieldDescriptorProto{Name: proto.String(field.name), Number: proto.Int32(int32(index + 1)), Label: &optional, Type: &field.kind}
		if field.typeName != "" {
			f.TypeName = proto.String(field.typeName)
		}
		fields = append(fields, f)
	}
	methods := []*descriptorpb.MethodDescriptorProto{}
	for _, name := range []string{"Login", "Refresh", "Read"} {
		methods = append(methods, &descriptorpb.MethodDescriptorProto{Name: proto.String(name), InputType: proto.String(".fixture.Input"), OutputType: proto.String(".fixture.Input")})
	}
	set := &descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{
		protodesc.ToFileDescriptorProto(structpb.File_google_protobuf_struct_proto),
		{Name: proto.String("independent.proto"), Package: proto.String("fixture"), Syntax: proto.String("proto3"), Dependency: []string{"google/protobuf/struct.proto"},
			MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Input"), Field: fields}},
			Service:     []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("Service"), Method: methods}}},
	}}
	data, err := proto.Marshal(set)
	require.NoError(t, err)
	path := filepath.Join(work, "state/artifacts/services/parity-fixture/descriptor.protoset")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	require.NoError(t, os.WriteFile(path, data, 0600))
}

func TestR13hReferenceInputUsesProtoJSONPresenceAndValueNull(t *testing.T) {
	if runtime.GOOS != "darwin" {
		return
	}
	work := t.TempDir()
	writeInputDescriptor(t, work)
	binary := writePreparationFile(t, work, "fixture-cli", "#!/bin/sh\nexit 0\n")
	require.NoError(t, os.Chmod(binary, 0700))
	received := make(chan map[string]any, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var value map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&value); err != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}
		received <- value
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	log, err := newSafeLog(filepath.Join(work, "gateway.log"), nil)
	require.NoError(t, err)
	defer log.Close()
	g := &gateway{binary: binary, work: work, address: strings.TrimPrefix(server.URL, "http://"), log: log}
	c := Case{Reference: Call{Service: "fixture", Method: "fixture.Service/Read", Input: map[string]any{"display_name": "example", "offset": json.Number("9007199254740993"), "enabled": false, "token": nil, "value": nil}}}
	_, err = g.invoker(c, 0)(context.Background(), "http://127.0.0.1:49152")
	require.NoError(t, err)
	require.Equal(t, map[string]any{"displayName": "example", "offset": "9007199254740993", "value": nil}, <-received)
	c.Reference.Input = map[string]any{"unknown": "never-send"}
	_, err = g.invoker(c, 1)(context.Background(), "http://127.0.0.1:49152")
	require.ErrorContains(t, err, "proto3 JSON input")
	require.Empty(t, received, "invalid input fails before reference RPC transport")
}
