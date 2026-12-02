package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

type referenceInputEncoder func(string, map[string]any) (map[string]any, error)

// Use the descriptor compiled by the imported reference. Ordinary proto3 null
// means absent; google.protobuf.Value null remains a real null. In particular,
// never recursively drop nulls from arbitrary Struct/Value business payloads.
func loadReferenceInputEncoder(work, service string) (referenceInputEncoder, error) {
	path := filepath.Join(work, "state", "artifacts", "services", service, "descriptor.protoset")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read imported reference descriptor: %w", err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("decode imported reference descriptor: %w", err)
	}
	files, err := protodesc.NewFiles(&set)
	if err != nil {
		return nil, fmt.Errorf("resolve imported reference descriptor: %w", err)
	}
	return func(method string, input map[string]any) (map[string]any, error) {
		name := protoreflect.FullName(strings.Replace(method, "/", ".", 1))
		descriptor, err := files.FindDescriptorByName(name)
		if err != nil {
			return nil, fmt.Errorf("reference descriptor has no requested RPC")
		}
		rpc, ok := descriptor.(protoreflect.MethodDescriptor)
		if !ok {
			return nil, fmt.Errorf("reference descriptor is not an RPC")
		}
		return canonicalProtoInput(rpc.Input(), input)
	}, nil
}

func canonicalProtoInput(descriptor protoreflect.MessageDescriptor, input map[string]any) (map[string]any, error) {
	data, err := json.Marshal(copyMap(input))
	if err != nil {
		return nil, fmt.Errorf("proto3 JSON input is not encodable")
	}
	message := dynamicpb.NewMessage(descriptor)
	if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal(data, message); err != nil {
		// Type errors can quote credential values; don't expose those diagnostics.
		return nil, fmt.Errorf("proto3 JSON input does not match the reference RPC fields and types")
	}
	data, err = (protojson.MarshalOptions{EmitUnpopulated: false}).Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("proto3 JSON input cannot be serialized")
	}
	var output map[string]any
	if err := decodeJSON(bytes.NewReader(data), &output); err != nil {
		return nil, err
	}
	return output, nil
}
