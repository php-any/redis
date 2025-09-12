package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCmdClass() data.ClassStmt {
	return &CmdClass{
		source:         nil,
		uint64Slice:    &CmdUint64SliceMethod{source: nil},
		fullName:       &CmdFullNameMethod{source: nil},
		int64:          &CmdInt64Method{source: nil},
		val:            &CmdValMethod{source: nil},
		err:            &CmdErrMethod{source: nil},
		float32Slice:   &CmdFloat32SliceMethod{source: nil},
		setErr:         &CmdSetErrMethod{source: nil},
		stringSlice:    &CmdStringSliceMethod{source: nil},
		slice:          &CmdSliceMethod{source: nil},
		name:           &CmdNameMethod{source: nil},
		float64:        &CmdFloat64Method{source: nil},
		uint64:         &CmdUint64Method{source: nil},
		float64Slice:   &CmdFloat64SliceMethod{source: nil},
		int:            &CmdIntMethod{source: nil},
		text:           &CmdTextMethod{source: nil},
		bool:           &CmdBoolMethod{source: nil},
		boolSlice:      &CmdBoolSliceMethod{source: nil},
		int64Slice:     &CmdInt64SliceMethod{source: nil},
		result:         &CmdResultMethod{source: nil},
		setFirstKeyPos: &CmdSetFirstKeyPosMethod{source: nil},
		args:           &CmdArgsMethod{source: nil},
		float32:        &CmdFloat32Method{source: nil},
		setVal:         &CmdSetValMethod{source: nil},
		string:         &CmdStringMethod{source: nil},
	}
}

func NewCmdClassFrom(source *v9src.Cmd) data.ClassStmt {
	return &CmdClass{
		source:         source,
		string:         &CmdStringMethod{source: source},
		val:            &CmdValMethod{source: source},
		bool:           &CmdBoolMethod{source: source},
		float64:        &CmdFloat64Method{source: source},
		text:           &CmdTextMethod{source: source},
		fullName:       &CmdFullNameMethod{source: source},
		setFirstKeyPos: &CmdSetFirstKeyPosMethod{source: source},
		setVal:         &CmdSetValMethod{source: source},
		boolSlice:      &CmdBoolSliceMethod{source: source},
		float64Slice:   &CmdFloat64SliceMethod{source: source},
		args:           &CmdArgsMethod{source: source},
		setErr:         &CmdSetErrMethod{source: source},
		result:         &CmdResultMethod{source: source},
		int64Slice:     &CmdInt64SliceMethod{source: source},
		slice:          &CmdSliceMethod{source: source},
		stringSlice:    &CmdStringSliceMethod{source: source},
		int64:          &CmdInt64Method{source: source},
		float32Slice:   &CmdFloat32SliceMethod{source: source},
		int:            &CmdIntMethod{source: source},
		name:           &CmdNameMethod{source: source},
		uint64:         &CmdUint64Method{source: source},
		uint64Slice:    &CmdUint64SliceMethod{source: source},
		err:            &CmdErrMethod{source: source},
		float32:        &CmdFloat32Method{source: source},
	}
}

type CmdClass struct {
	node.Node
	source         *v9src.Cmd
	string         data.Method
	stringSlice    data.Method
	setErr         data.Method
	slice          data.Method
	uint64         data.Method
	bool           data.Method
	float32Slice   data.Method
	setFirstKeyPos data.Method
	float64Slice   data.Method
	result         data.Method
	args           data.Method
	int            data.Method
	setVal         data.Method
	name           data.Method
	uint64Slice    data.Method
	val            data.Method
	float32        data.Method
	fullName       data.Method
	int64          data.Method
	text           data.Method
	float64        data.Method
	boolSlice      data.Method
	int64Slice     data.Method
	err            data.Method
}

func (s *CmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCmdClassFrom(&v9src.Cmd{}), ctx.CreateBaseContext()), nil
}

func (s *CmdClass) GetName() string         { return "redis\\Cmd" }
func (s *CmdClass) GetExtend() *string      { return nil }
func (s *CmdClass) GetImplements() []string { return nil }
func (s *CmdClass) AsString() string        { return "Cmd{}" }
func (s *CmdClass) GetSource() any          { return s.source }
func (s *CmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "uint64":
		return s.uint64, true
	case "uint64Slice":
		return s.uint64Slice, true
	case "result":
		return s.result, true
	case "boolSlice":
		return s.boolSlice, true
	case "val":
		return s.val, true
	case "setVal":
		return s.setVal, true
	case "int":
		return s.int, true
	case "slice":
		return s.slice, true
	case "stringSlice":
		return s.stringSlice, true
	case "float64":
		return s.float64, true
	case "fullName":
		return s.fullName, true
	case "float64Slice":
		return s.float64Slice, true
	case "setErr":
		return s.setErr, true
	case "float32":
		return s.float32, true
	case "text":
		return s.text, true
	case "int64":
		return s.int64, true
	case "int64Slice":
		return s.int64Slice, true
	case "bool":
		return s.bool, true
	case "err":
		return s.err, true
	case "float32Slice":
		return s.float32Slice, true
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *CmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.setVal,
		s.uint64Slice,
		s.args,
		s.bool,
		s.int64,
		s.int64Slice,
		s.string,
		s.fullName,
		s.result,
		s.text,
		s.uint64,
		s.int,
		s.float32Slice,
		s.boolSlice,
		s.float64,
		s.float64Slice,
		s.slice,
		s.val,
		s.float32,
		s.setFirstKeyPos,
		s.name,
		s.setErr,
		s.stringSlice,
	}
}

func (s *CmdClass) GetConstruct() data.Method { return nil }

func (s *CmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *CmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *CmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
