package cp

import (
	_ "embed"

	"google.golang.org/protobuf/runtime/protoimpl"
	"google.golang.org/protobuf/types/descriptorpb"
)

const OptionsProtoPath = "options.proto"

//go:embed options.proto
var OptionsProtoSource string

var E_GoType = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*string)(nil),
	Field:         50010,
	Name:          "cp.go_type",
	Tag:           "bytes,50010,opt,name=go_type",
	Filename:      OptionsProtoPath,
}

var E_JsType = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*string)(nil),
	Field:         50011,
	Name:          "cp.js_type",
	Tag:           "bytes,50011,opt,name=js_type",
	Filename:      OptionsProtoPath,
}

var E_GoEncode = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50012,
	Name:          "cp.go_encode",
	Tag:           "varint,50012,opt,name=go_encode",
	Filename:      OptionsProtoPath,
}

var E_JsEncode = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50013,
	Name:          "cp.js_encode",
	Tag:           "varint,50013,opt,name=js_encode",
	Filename:      OptionsProtoPath,
}

var E_GoIgnore = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50014,
	Name:          "cp.go_ignore",
	Tag:           "varint,50014,opt,name=go_ignore",
	Filename:      OptionsProtoPath,
}

var E_GoSlicePtr = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50021,
	Name:          "cp.go_slice_ptr",
	Tag:           "varint,50021,opt,name=go_slice_ptr",
	Filename:      OptionsProtoPath,
}

var E_GoValue = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50022,
	Name:          "cp.go_value",
	Tag:           "varint,50022,opt,name=go_value",
	Filename:      OptionsProtoPath,
}

var E_JsIgnore = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50015,
	Name:          "cp.js_ignore",
	Tag:           "varint,50015,opt,name=js_ignore",
	Filename:      OptionsProtoPath,
}

var E_TsType = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*string)(nil),
	Field:         50016,
	Name:          "cp.ts_type",
	Tag:           "bytes,50016,opt,name=ts_type",
	Filename:      OptionsProtoPath,
}

var E_TsEncode = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50017,
	Name:          "cp.ts_encode",
	Tag:           "varint,50017,opt,name=ts_encode",
	Filename:      OptionsProtoPath,
}

var E_TsIgnore = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50018,
	Name:          "cp.ts_ignore",
	Tag:           "varint,50018,opt,name=ts_ignore",
	Filename:      OptionsProtoPath,
}

var E_JsonIgnore = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50019,
	Name:          "cp.json_ignore",
	Tag:           "varint,50019,opt,name=json_ignore",
	Filename:      OptionsProtoPath,
}

var E_AuditIgnore = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.FieldOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50020,
	Name:          "cp.audit_ignore",
	Tag:           "varint,50020,opt,name=audit_ignore",
	Filename:      OptionsProtoPath,
}

var E_GoCustom = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50013,
	Name:          "cp.go_custom",
	Tag:           "varint,50013,opt,name=go_custom",
	Filename:      OptionsProtoPath,
}

var E_OperationId = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*string)(nil),
	Field:         50031,
	Name:          "cp.operation_id",
	Tag:           "bytes,50031,opt,name=operation_id",
	Filename:      OptionsProtoPath,
}

var E_Audit = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*int32)(nil),
	Field:         50032,
	Name:          "cp.audit",
	Tag:           "varint,50032,opt,name=audit,enum=cp.AuditMode",
	Filename:      OptionsProtoPath,
}

var E_Compression = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*int32)(nil),
	Field:         50033,
	Name:          "cp.compression",
	Tag:           "varint,50033,opt,name=compression,enum=cp.CompressionMode",
	Filename:      OptionsProtoPath,
}

var E_Url = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*string)(nil),
	Field:         50034,
	Name:          "cp.url",
	Tag:           "bytes,50034,opt,name=url",
	Filename:      OptionsProtoPath,
}

var E_MultipartResponse = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50035,
	Name:          "cp.multipart_response",
	Tag:           "varint,50035,opt,name=multipart_response",
	Filename:      OptionsProtoPath,
}

var E_HttpMethod = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*int32)(nil),
	Field:         50036,
	Name:          "cp.http_method",
	Tag:           "varint,50036,opt,name=http_method,enum=cp.HttpMethod",
	Filename:      OptionsProtoPath,
}

var E_GoUnvalidated = &protoimpl.ExtensionInfo{
	ExtendedType:  (*descriptorpb.MethodOptions)(nil),
	ExtensionType: (*bool)(nil),
	Field:         50037,
	Name:          "cp.go_unvalidated",
	Tag:           "varint,50037,opt,name=go_unvalidated",
	Filename:      OptionsProtoPath,
}
