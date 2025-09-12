package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewStringCmdClass() data.ClassStmt {
	return &StringCmdClass{
		source:         nil,
		int:            &StringCmdIntMethod{source: nil},
		setVal:         &StringCmdSetValMethod{source: nil},
		err:            &StringCmdErrMethod{source: nil},
		val:            &StringCmdValMethod{source: nil},
		fullName:       &StringCmdFullNameMethod{source: nil},
		setErr:         &StringCmdSetErrMethod{source: nil},
		time:           &StringCmdTimeMethod{source: nil},
		bool:           &StringCmdBoolMethod{source: nil},
		setFirstKeyPos: &StringCmdSetFirstKeyPosMethod{source: nil},
		result:         &StringCmdResultMethod{source: nil},
		uint64:         &StringCmdUint64Method{source: nil},
		int64:          &StringCmdInt64Method{source: nil},
		args:           &StringCmdArgsMethod{source: nil},
		scan:           &StringCmdScanMethod{source: nil},
		float64:        &StringCmdFloat64Method{source: nil},
		bytes:          &StringCmdBytesMethod{source: nil},
		float32:        &StringCmdFloat32Method{source: nil},
		name:           &StringCmdNameMethod{source: nil},
		string:         &StringCmdStringMethod{source: nil},
	}
}

func NewStringCmdClassFrom(source *v9src.StringCmd) data.ClassStmt {
	return &StringCmdClass{
		source:         source,
		val:            &StringCmdValMethod{source: source},
		bool:           &StringCmdBoolMethod{source: source},
		int64:          &StringCmdInt64Method{source: source},
		args:           &StringCmdArgsMethod{source: source},
		float32:        &StringCmdFloat32Method{source: source},
		setVal:         &StringCmdSetValMethod{source: source},
		time:           &StringCmdTimeMethod{source: source},
		uint64:         &StringCmdUint64Method{source: source},
		fullName:       &StringCmdFullNameMethod{source: source},
		scan:           &StringCmdScanMethod{source: source},
		err:            &StringCmdErrMethod{source: source},
		int:            &StringCmdIntMethod{source: source},
		result:         &StringCmdResultMethod{source: source},
		setErr:         &StringCmdSetErrMethod{source: source},
		name:           &StringCmdNameMethod{source: source},
		bytes:          &StringCmdBytesMethod{source: source},
		setFirstKeyPos: &StringCmdSetFirstKeyPosMethod{source: source},
		float64:        &StringCmdFloat64Method{source: source},
		string:         &StringCmdStringMethod{source: source},
	}
}

type StringCmdClass struct {
	node.Node
	source         *v9src.StringCmd
	name           data.Method
	scan           data.Method
	result         data.Method
	bool           data.Method
	float64        data.Method
	int64          data.Method
	int            data.Method
	bytes          data.Method
	err            data.Method
	setVal         data.Method
	string         data.Method
	time           data.Method
	setErr         data.Method
	uint64         data.Method
	val            data.Method
	setFirstKeyPos data.Method
	float32        data.Method
	fullName       data.Method
	args           data.Method
}

func (s *StringCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewStringCmdClassFrom(&v9src.StringCmd{}), ctx.CreateBaseContext()), nil
}

func (s *StringCmdClass) GetName() string         { return "redis\\StringCmd" }
func (s *StringCmdClass) GetExtend() *string      { return nil }
func (s *StringCmdClass) GetImplements() []string { return nil }
func (s *StringCmdClass) AsString() string        { return "StringCmd{}" }
func (s *StringCmdClass) GetSource() any          { return s.source }
func (s *StringCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "float32":
		return s.float32, true
	case "bytes":
		return s.bytes, true
	case "result":
		return s.result, true
	case "bool":
		return s.bool, true
	case "setErr":
		return s.setErr, true
	case "scan":
		return s.scan, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "int":
		return s.int, true
	case "int64":
		return s.int64, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "uint64":
		return s.uint64, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "val":
		return s.val, true
	case "float64":
		return s.float64, true
	case "args":
		return s.args, true
	case "time":
		return s.time, true
	}
	return nil, false
}

func (s *StringCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setFirstKeyPos,
		s.scan,
		s.fullName,
		s.val,
		s.name,
		s.setErr,
		s.setVal,
		s.string,
		s.bool,
		s.float64,
		s.uint64,
		s.args,
		s.bytes,
		s.float32,
		s.result,
		s.time,
		s.int64,
		s.err,
		s.int,
	}
}

func (s *StringCmdClass) GetConstruct() data.Method { return nil }

func (s *StringCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *StringCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *StringCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
