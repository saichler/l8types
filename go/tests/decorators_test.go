/*
© 2025 Sharon Aicler (saichler@gmail.com)

Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
You may obtain a copy of the License at:

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tests

import (
	"testing"

	"github.com/saichler/l8types/go/testtypes"
	"github.com/saichler/l8types/go/types/l8reflect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// fieldOptions returns the options of a field of a generated message. A field
// declared without options has a nil options message.
func fieldOptions(t *testing.T, msg proto.Message, field string) *descriptorpb.FieldOptions {
	fd := msg.ProtoReflect().Descriptor().Fields().ByName(protoreflect.Name(field))
	if fd == nil {
		t.Fatalf("field %s not found on %s", field, msg.ProtoReflect().Descriptor().Name())
	}
	opts, ok := fd.Options().(*descriptorpb.FieldOptions)
	if !ok {
		t.Fatalf("field %s options are not FieldOptions", field)
	}
	return opts
}

func TestDecoratorOptionsInBindings(t *testing.T) {
	m := &testtypes.TestDecorated{}
	ints := []struct {
		field string
		ext   protoreflect.ExtensionType
		want  int32
	}{
		{"decorated_id", l8reflect.E_PrimaryKey, 1},
		{"region", l8reflect.E_PrimaryKey, 2},
		{"name", l8reflect.E_UniqueKey, 1},
		{"category", l8reflect.E_NonUniqueKey, 1},
	}
	if fieldOptions(t, m, "count") != nil {
		t.Fatal("count is declared without options")
	}
	for _, c := range ints {
		got := proto.GetExtension(fieldOptions(t, m, c.field), c.ext).(int32)
		if got != c.want {
			t.Fatalf("%s: expected %d, got %d", c.field, c.want, got)
		}
	}
	bools := []struct {
		field string
		ext   protoreflect.ExtensionType
		want  bool
	}{
		{"labels", l8reflect.E_AlwaysFull, true},
		{"secret", l8reflect.E_Aimask, true},
		{"sub", l8reflect.E_Aimask, true},
		{"name", l8reflect.E_Aimask, false},
	}
	for _, c := range bools {
		got := proto.GetExtension(fieldOptions(t, m, c.field), c.ext).(bool)
		if got != c.want {
			t.Fatalf("%s: expected %v, got %v", c.field, c.want, got)
		}
	}
	sub := &testtypes.TestDecoratedSub{}
	if proto.GetExtension(fieldOptions(t, sub, "sub_id"), l8reflect.E_PrimaryKey).(int32) != 1 {
		t.Fatal("TestDecoratedSub.sub_id is not primary key position 1")
	}
	if !proto.GetExtension(fieldOptions(t, sub, "tags"), l8reflect.E_AlwaysFull).(bool) {
		t.Fatal("TestDecoratedSub.tags is not always_full")
	}
}

func TestDecoratorTypeEnum(t *testing.T) {
	for _, removed := range []int32{4, 5, 7, 8} {
		if _, ok := l8reflect.L8DecoratorType_name[removed]; ok {
			t.Fatalf("decorator type %d should be removed", removed)
		}
	}
	if l8reflect.L8DecoratorType_Aimask != 10 {
		t.Fatalf("expected Aimask = 10, got %d", l8reflect.L8DecoratorType_Aimask)
	}
	if l8reflect.L8DecoratorType_Invalid != 0 {
		t.Fatal("expected Invalid = 0")
	}
}

func TestOperationalOptionInBindings(t *testing.T) {
	m := &testtypes.TestOperational{}
	cases := []struct {
		field string
		want  bool
	}{
		{"status", true},
		{"load", true},
		{"live", true},
		{"counters", true},
		{"info", false},
		{"items", false},
		{"item_map", false},
	}
	for _, c := range cases {
		opts := fieldOptions(t, m, c.field)
		got := opts != nil && proto.GetExtension(opts, l8reflect.E_Operational).(bool)
		if got != c.want {
			t.Fatalf("%s: expected operational %v, got %v", c.field, c.want, got)
		}
	}
	if !proto.GetExtension(fieldOptions(t, &testtypes.TestOperationalSub{}, "state"), l8reflect.E_Operational).(bool) {
		t.Fatal("TestOperationalSub.state is not operational")
	}
	key := fieldOptions(t, &testtypes.TestOperationalKey{}, "key_id")
	if proto.GetExtension(key, l8reflect.E_PrimaryKey).(int32) != 1 || !proto.GetExtension(key, l8reflect.E_Operational).(bool) {
		t.Fatal("TestOperationalKey.key_id should be primary key 1 and operational")
	}
	if l8reflect.L8DecoratorType_Operational != 11 {
		t.Fatalf("expected Operational = 11, got %d", l8reflect.L8DecoratorType_Operational)
	}
}

func TestSecretOptionInBindings(t *testing.T) {
	cases := []struct {
		msg   proto.Message
		field string
		want  bool
	}{
		{&testtypes.TestSecret{}, "password", true},
		{&testtypes.TestSecret{}, "secret_id", false},
		{&testtypes.TestSecretSub{}, "token", true},
		{&testtypes.TestSecretKey{}, "key_id", true},
	}
	for _, c := range cases {
		opts := fieldOptions(t, c.msg, c.field)
		got := opts != nil && proto.GetExtension(opts, l8reflect.E_Secret).(bool)
		if got != c.want {
			t.Fatalf("%s: expected secret %v, got %v", c.field, c.want, got)
		}
	}
	if l8reflect.L8DecoratorType_Secret != 12 {
		t.Fatal("the Secret decorator type must be 12")
	}
}
