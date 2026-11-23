package authzv1

import (
	"reflect"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// populate sets every field of m to a non-zero value.
func populate(m protoreflect.Message) {
	fields := m.Descriptor().Fields()
	for i := range fields.Len() {
		f := fields.Get(i)
		switch {
		case f.IsList():
			l := m.Mutable(f).List()
			if f.Kind() == protoreflect.MessageKind {
				e := l.NewElement()
				populate(e.Message())
				l.Append(e)
			} else {
				l.Append(scalar(f))
			}
		case f.Kind() == protoreflect.MessageKind:
			populate(m.Mutable(f).Message())
		default:
			m.Set(f, scalar(f))
		}
	}
}

func scalar(f protoreflect.FieldDescriptor) protoreflect.Value {
	switch f.Kind() {
	case protoreflect.StringKind:
		return protoreflect.ValueOfString("v-" + string(f.Name()))
	case protoreflect.BoolKind:
		return protoreflect.ValueOfBool(true)
	case protoreflect.Int64Kind:
		return protoreflect.ValueOfInt64(42)
	case protoreflect.EnumKind:
		return protoreflect.ValueOfEnum(f.Enum().Values().Get(1).Number())
	default:
		panic("unhandled kind " + f.Kind().String())
	}
}

func TestMessages(t *testing.T) {
	msgs := File_authz_v1_authz_proto.Messages()
	for i := range msgs.Len() {
		md := msgs.Get(i)
		t.Run(string(md.Name()), func(t *testing.T) {
			mt, err := protoregistry.GlobalTypes.FindMessageByName(md.FullName())
			if err != nil {
				t.Fatal(err)
			}
			in := mt.New().Interface()
			populate(in.ProtoReflect())

			b, err := proto.Marshal(in)
			if err != nil {
				t.Fatal(err)
			}
			out := mt.New().Interface()
			if err := proto.Unmarshal(b, out); err != nil || !proto.Equal(in, out) {
				t.Fatalf("round trip: %v, equal=%v", err, proto.Equal(in, out))
			}
			if s := out.(interface{ String() string }).String(); s == "" {
				t.Error("String() of a populated message is empty")
			}
			if _, path := out.(interface{ Descriptor() ([]byte, []int) }).Descriptor(); path[0] != md.Index() {
				t.Errorf("Descriptor() index = %v, want %d", path, md.Index())
			}
			checkGetters(t, reflect.ValueOf(out))

			out.(interface{ Reset() }).Reset()
			if !proto.Equal(out, mt.New().Interface()) {
				t.Error("Reset() left fields set")
			}
		})
	}
}

// checkGetters calls every Get* method: on the populated message it must return a
// non-zero value, on a nil message the zero value.
func checkGetters(t *testing.T, msg reflect.Value) {
	t.Helper()
	nilMsg := reflect.Zero(msg.Type())
	for i := range msg.NumMethod() {
		name := msg.Type().Method(i).Name
		if !strings.HasPrefix(name, "Get") {
			continue
		}
		if got := msg.Method(i).Call(nil)[0]; got.IsZero() {
			t.Errorf("%s() on populated message is zero", name)
		}
		if got := nilMsg.Method(i).Call(nil)[0]; !got.IsZero() {
			t.Errorf("%s() on nil message = %v, want zero", name, got)
		}
	}
}

func TestReason(t *testing.T) {
	values := File_authz_v1_authz_proto.Enums().ByName("Reason").Values()
	for i := range values.Len() {
		v := values.Get(i)
		r := Reason(v.Number())
		if r.String() != string(v.Name()) || *r.Enum() != r || r.Number() != v.Number() {
			t.Errorf("Reason(%d) = %s", v.Number(), r)
		}
		if r.Descriptor() != v.Parent() || r.Type().Descriptor() != v.Parent() {
			t.Errorf("Reason(%d) descriptor mismatch", v.Number())
		}
	}
	if _, path := Reason(0).EnumDescriptor(); len(path) != 1 || path[0] != 0 {
		t.Errorf("EnumDescriptor() path = %v", path)
	}
}
