package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewJSONSliceCmdClass() data.ClassStmt {
	return &JSONSliceCmdClass{
		source:         nil,
		args:           &JSONSliceCmdArgsMethod{source: nil},
		err:            &JSONSliceCmdErrMethod{source: nil},
		fullName:       &JSONSliceCmdFullNameMethod{source: nil},
		result:         &JSONSliceCmdResultMethod{source: nil},
		setErr:         &JSONSliceCmdSetErrMethod{source: nil},
		setFirstKeyPos: &JSONSliceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &JSONSliceCmdSetValMethod{source: nil},
		val:            &JSONSliceCmdValMethod{source: nil},
		name:           &JSONSliceCmdNameMethod{source: nil},
		string:         &JSONSliceCmdStringMethod{source: nil},
	}
}

func NewJSONSliceCmdClassFrom(source *v9src.JSONSliceCmd) data.ClassStmt {
	return &JSONSliceCmdClass{
		source:         source,
		err:            &JSONSliceCmdErrMethod{source: source},
		setVal:         &JSONSliceCmdSetValMethod{source: source},
		string:         &JSONSliceCmdStringMethod{source: source},
		val:            &JSONSliceCmdValMethod{source: source},
		name:           &JSONSliceCmdNameMethod{source: source},
		result:         &JSONSliceCmdResultMethod{source: source},
		fullName:       &JSONSliceCmdFullNameMethod{source: source},
		args:           &JSONSliceCmdArgsMethod{source: source},
		setErr:         &JSONSliceCmdSetErrMethod{source: source},
		setFirstKeyPos: &JSONSliceCmdSetFirstKeyPosMethod{source: source},
	}
}

type JSONSliceCmdClass struct {
	node.Node
	source         *v9src.JSONSliceCmd
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	err            data.Method
	setFirstKeyPos data.Method
	val            data.Method
	args           data.Method
	fullName       data.Method
	name           data.Method
	string         data.Method
}

func (s *JSONSliceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewJSONSliceCmdClassFrom(&v9src.JSONSliceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *JSONSliceCmdClass) GetName() string         { return "redis\\JSONSliceCmd" }
func (s *JSONSliceCmdClass) GetExtend() *string      { return nil }
func (s *JSONSliceCmdClass) GetImplements() []string { return nil }
func (s *JSONSliceCmdClass) AsString() string        { return "JSONSliceCmd{}" }
func (s *JSONSliceCmdClass) GetSource() any          { return s.source }
func (s *JSONSliceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "result":
		return s.result, true
	case "err":
		return s.err, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *JSONSliceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.fullName,
		s.name,
		s.setFirstKeyPos,
		s.args,
		s.setErr,
		s.setVal,
		s.string,
		s.result,
		s.val,
	}
}

func (s *JSONSliceCmdClass) GetConstruct() data.Method { return nil }

func (s *JSONSliceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *JSONSliceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *JSONSliceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
