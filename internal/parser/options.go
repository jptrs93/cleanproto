package parser

import (
	"fmt"
	"strings"

	"github.com/jptrs93/cleanproto"
	"github.com/jptrs93/cleanproto/internal/ir"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

const optionsProtoPath = cp.OptionsProtoPath

var optionsProtoSource = cp.OptionsProtoSource

const validateProtoPath = cp.ValidateProtoPath

var validateProtoSource = cp.ValidateProtoSource

var E_GoType = cp.E_GoType
var E_JsType = cp.E_JsType
var E_GoEncode = cp.E_GoEncode
var E_JsEncode = cp.E_JsEncode
var E_GoIgnore = cp.E_GoIgnore
var E_GoSlicePtr = cp.E_GoSlicePtr
var E_GoValue = cp.E_GoValue
var E_JsIgnore = cp.E_JsIgnore
var E_TsType = cp.E_TsType
var E_TsEncode = cp.E_TsEncode
var E_TsIgnore = cp.E_TsIgnore
var E_JsonIgnore = cp.E_JsonIgnore
var E_AuditIgnore = cp.E_AuditIgnore
var E_GoCustom = cp.E_GoCustom
var E_OperationId = cp.E_OperationId
var E_Audit = cp.E_Audit
var E_Compression = cp.E_Compression
var E_Url = cp.E_Url
var E_MultipartResponse = cp.E_MultipartResponse
var E_HttpMethod = cp.E_HttpMethod
var E_GoUnvalidated = cp.E_GoUnvalidated

func goTypeFromFieldOptions(field protoreflect.FieldDescriptor) (string, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return "", nil
	}
	val := proto.GetExtension(opts, E_GoType)
	str, ok := val.(string)
	if !ok || str == "" {
		return "", nil
	}
	return str, nil
}

func jsTypeFromFieldOptions(field protoreflect.FieldDescriptor) (string, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return "", nil
	}
	val := proto.GetExtension(opts, E_JsType)
	str, ok := val.(string)
	if !ok || str == "" {
		return "", nil
	}
	return str, nil
}

func tsTypeFromFieldOptions(field protoreflect.FieldDescriptor) (string, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return "", nil
	}
	val := proto.GetExtension(opts, E_TsType)
	str, ok := val.(string)
	if !ok || str == "" {
		return "", nil
	}
	return str, nil
}

func goEncodeFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return true, nil
	}
	if !proto.HasExtension(opts, E_GoEncode) {
		return true, nil
	}
	val := proto.GetExtension(opts, E_GoEncode)
	b, ok := val.(bool)
	if !ok {
		return true, nil
	}
	return b, nil
}

func jsEncodeFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return true, nil
	}
	if !proto.HasExtension(opts, E_JsEncode) {
		return true, nil
	}
	val := proto.GetExtension(opts, E_JsEncode)
	b, ok := val.(bool)
	if !ok {
		return true, nil
	}
	return b, nil
}

func tsEncodeFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return true, nil
	}
	if !proto.HasExtension(opts, E_TsEncode) {
		return true, nil
	}
	val := proto.GetExtension(opts, E_TsEncode)
	b, ok := val.(bool)
	if !ok {
		return true, nil
	}
	return b, nil
}

func goIgnoreFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false, nil
	}
	val := proto.GetExtension(opts, E_GoIgnore)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func goSlicePtrFromFieldOptions(field protoreflect.FieldDescriptor) (*bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return nil, nil
	}
	if !proto.HasExtension(opts, E_GoSlicePtr) {
		return nil, nil
	}
	val := proto.GetExtension(opts, E_GoSlicePtr)
	b, ok := val.(bool)
	if !ok {
		return nil, nil
	}
	return &b, nil
}

func goValueFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false, nil
	}
	if !proto.HasExtension(opts, E_GoValue) {
		return false, nil
	}
	val := proto.GetExtension(opts, E_GoValue)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func jsIgnoreFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false, nil
	}
	val := proto.GetExtension(opts, E_JsIgnore)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func tsIgnoreFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false, nil
	}
	val := proto.GetExtension(opts, E_TsIgnore)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func jsonIgnoreFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false, nil
	}
	val := proto.GetExtension(opts, E_JsonIgnore)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func goCustomFromMethodOptions(method protoreflect.MethodDescriptor) (bool, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return false, nil
	}
	if !proto.HasExtension(opts, E_GoCustom) {
		return false, nil
	}
	val := proto.GetExtension(opts, E_GoCustom)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func goUnvalidatedFromMethodOptions(method protoreflect.MethodDescriptor) (bool, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return false, nil
	}
	if !proto.HasExtension(opts, E_GoUnvalidated) {
		return false, nil
	}
	val := proto.GetExtension(opts, E_GoUnvalidated)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func operationIDFromMethodOptions(method protoreflect.MethodDescriptor) (string, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return "", nil
	}
	if !proto.HasExtension(opts, E_OperationId) {
		return "", nil
	}
	val := proto.GetExtension(opts, E_OperationId)
	str, ok := val.(string)
	if !ok || str == "" {
		return "", nil
	}
	return str, nil
}

func urlFromMethodOptions(method protoreflect.MethodDescriptor) (string, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return "", nil
	}
	if !proto.HasExtension(opts, E_Url) {
		return "", nil
	}
	val := proto.GetExtension(opts, E_Url)
	str, ok := val.(string)
	if !ok || str == "" {
		return "", nil
	}
	if !strings.HasPrefix(str, "/") {
		return "", fmt.Errorf("cp.url must start with /: %s", method.FullName())
	}
	return str, nil
}

func auditFromMethodOptions(method protoreflect.MethodDescriptor) (ir.AuditMode, error) {
	raw, err := enumFromMethodOptions(method, 50032)
	if err != nil {
		return 0, err
	}
	mode := ir.AuditMode(raw)
	if mode < ir.AuditModeUnspecified || mode > ir.AuditModeFull {
		return 0, fmt.Errorf("unknown cp.AuditMode value %d on %s", raw, method.FullName())
	}
	return mode, nil
}

func httpMethodFromMethodOptions(method protoreflect.MethodDescriptor) (ir.HTTPMethod, error) {
	raw, err := enumFromMethodOptions(method, 50036)
	if err != nil {
		return 0, err
	}
	m := ir.HTTPMethod(raw)
	if m < ir.HTTPMethodUnspecified || m > ir.HTTPMethodDelete {
		return 0, fmt.Errorf("unknown cp.HttpMethod value %d on %s", raw, method.FullName())
	}
	return m, nil
}

func multipartResponseFromMethodOptions(method protoreflect.MethodDescriptor) (bool, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return false, nil
	}
	if !proto.HasExtension(opts, E_MultipartResponse) {
		return false, nil
	}
	val := proto.GetExtension(opts, E_MultipartResponse)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func compressionFromMethodOptions(method protoreflect.MethodDescriptor) (int32, error) {
	return enumFromMethodOptions(method, 50033)
}

// enumFromMethodOptions reads an enum-typed method-option extension by field
// number, falling back to the unknown-fields wire when the extension was not
// registered with the descriptor pool.
func enumFromMethodOptions(method protoreflect.MethodDescriptor, fieldNumber protowire.Number) (int32, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return 0, nil
	}
	found := false
	mode := int32(0)
	opts.ProtoReflect().Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if !fd.IsExtension() || fd.Number() != fieldNumber {
			return true
		}
		found = true
		mode = int32(v.Enum())
		return false
	})
	if found {
		return mode, nil
	}
	unknown := opts.ProtoReflect().GetUnknown()
	for len(unknown) > 0 {
		num, typ, n := protowire.ConsumeTag(unknown)
		if n < 0 {
			return 0, protowire.ParseError(n)
		}
		unknown = unknown[n:]
		if num != fieldNumber {
			m := protowire.ConsumeFieldValue(num, typ, unknown)
			if m < 0 {
				return 0, protowire.ParseError(m)
			}
			unknown = unknown[m:]
			continue
		}
		if typ != protowire.VarintType {
			m := protowire.ConsumeFieldValue(num, typ, unknown)
			if m < 0 {
				return 0, protowire.ParseError(m)
			}
			unknown = unknown[m:]
			continue
		}
		value, m := protowire.ConsumeVarint(unknown)
		if m < 0 {
			return 0, protowire.ParseError(m)
		}
		return int32(value), nil
	}
	return 0, nil
}

func auditIgnoreFromFieldOptions(field protoreflect.FieldDescriptor) (bool, error) {
	opts, ok := field.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false, nil
	}
	val := proto.GetExtension(opts, E_AuditIgnore)
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

func policyFromMethodOptions(method protoreflect.MethodDescriptor) (int32, []string, error) {
	opts, ok := method.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return 0, nil, nil
	}
	var policyType int32
	var scopes []string
	found := false
	opts.ProtoReflect().Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if !fd.IsExtension() || fd.Number() != 50030 {
			return true
		}
		found = true
		msg := v.Message()
		md := msg.Descriptor()
		if pf := md.Fields().ByName("policy_type"); pf != nil && msg.Has(pf) {
			policyType = int32(msg.Get(pf).Enum())
		}
		if sf := md.Fields().ByName("scopes"); sf != nil && msg.Has(sf) {
			list := msg.Get(sf).List()
			for i := 0; i < list.Len(); i++ {
				scopes = append(scopes, list.Get(i).String())
			}
		}
		return false
	})
	if found {
		return policyType, scopes, nil
	}
	unknown := opts.ProtoReflect().GetUnknown()
	for len(unknown) > 0 {
		num, typ, n := protowire.ConsumeTag(unknown)
		if n < 0 {
			return 0, nil, protowire.ParseError(n)
		}
		unknown = unknown[n:]
		if num != 50030 {
			m := protowire.ConsumeFieldValue(num, typ, unknown)
			if m < 0 {
				return 0, nil, protowire.ParseError(m)
			}
			unknown = unknown[m:]
			continue
		}
		if typ != protowire.BytesType {
			m := protowire.ConsumeFieldValue(num, typ, unknown)
			if m < 0 {
				return 0, nil, protowire.ParseError(m)
			}
			unknown = unknown[m:]
			continue
		}
		value, m := protowire.ConsumeBytes(unknown)
		if m < 0 {
			return 0, nil, protowire.ParseError(m)
		}
		return parsePolicyBytes(value)
	}
	return 0, nil, nil
}

func parsePolicyBytes(value []byte) (int32, []string, error) {
	policyType := int32(0)
	var scopes []string
	for len(value) > 0 {
		fnum, ftyp, fn := protowire.ConsumeTag(value)
		if fn < 0 {
			return 0, nil, protowire.ParseError(fn)
		}
		value = value[fn:]
		switch {
		case fnum == 1 && ftyp == protowire.VarintType:
			v, vn := protowire.ConsumeVarint(value)
			if vn < 0 {
				return 0, nil, protowire.ParseError(vn)
			}
			policyType = int32(v)
			value = value[vn:]
		case fnum == 2 && ftyp == protowire.BytesType:
			s, sn := protowire.ConsumeString(value)
			if sn < 0 {
				return 0, nil, protowire.ParseError(sn)
			}
			scopes = append(scopes, s)
			value = value[sn:]
		default:
			sn := protowire.ConsumeFieldValue(fnum, ftyp, value)
			if sn < 0 {
				return 0, nil, protowire.ParseError(sn)
			}
			value = value[sn:]
		}
	}
	return policyType, scopes, nil
}

func goPackageFromOptions(file protoreflect.FileDescriptor) string {
	opts, ok := file.Options().(*descriptorpb.FileOptions)
	if !ok || opts == nil {
		return ""
	}
	goPkg := opts.GetGoPackage()
	if goPkg == "" {
		return ""
	}
	if strings.Contains(goPkg, ";") {
		parts := strings.Split(goPkg, ";")
		return parts[len(parts)-1]
	}
	goPkg = strings.TrimSuffix(goPkg, "/")
	if idx := strings.LastIndex(goPkg, "/"); idx != -1 {
		return goPkg[idx+1:]
	}
	return goPkg
}
