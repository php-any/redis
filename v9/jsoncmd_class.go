package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewJSONCmdClass() data.ClassStmt {
	return &JSONCmdClass{
		source:         nil,
		string:         &JSONCmdStringMethod{source: nil},
		setErr:         &JSONCmdSetErrMethod{source: nil},
		val:            &JSONCmdValMethod{source: nil},
		err:            &JSONCmdErrMethod{source: nil},
		fullName:       &JSONCmdFullNameMethod{source: nil},
		setFirstKeyPos: &JSONCmdSetFirstKeyPosMethod{source: nil},
		expanded:       &JSONCmdExpandedMethod{source: nil},
		args:           &JSONCmdArgsMethod{source: nil},
		name:           &JSONCmdNameMethod{source: nil},
		result:         &JSONCmdResultMethod{source: nil},
		setVal:         &JSONCmdSetValMethod{source: nil},
	}
}

func NewJSONCmdClassFrom(source *v9src.JSONCmd) data.ClassStmt {
	return &JSONCmdClass{
		source:         source,
		err:            &JSONCmdErrMethod{source: source},
		expanded:       &JSONCmdExpandedMethod{source: source},
		fullName:       &JSONCmdFullNameMethod{source: source},
		setErr:         &JSONCmdSetErrMethod{source: source},
		setVal:         &JSONCmdSetValMethod{source: source},
		val:            &JSONCmdValMethod{source: source},
		name:           &JSONCmdNameMethod{source: source},
		result:         &JSONCmdResultMethod{source: source},
		args:           &JSONCmdArgsMethod{source: source},
		setFirstKeyPos: &JSONCmdSetFirstKeyPosMethod{source: source},
		string:         &JSONCmdStringMethod{source: source},
	}
}

type JSONCmdClass struct {
	node.Node
	source         *v9src.JSONCmd
	err            data.Method
	fullName       data.Method
	result         data.Method
	setFirstKeyPos data.Method
	string         data.Method
	expanded       data.Method
	name           data.Method
	setVal         data.Method
	val            data.Method
	setErr         data.Method
	args           data.Method
}

func (s *JSONCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewJSONCmdClassFrom(&v9src.JSONCmd{}), ctx.CreateBaseContext()), nil
}

func (s *JSONCmdClass) GetName() string         { return "redis\\JSONCmd" }
func (s *JSONCmdClass) GetExtend() *string      { return nil }
func (s *JSONCmdClass) GetImplements() []string { return nil }
func (s *JSONCmdClass) AsString() string        { return "JSONCmd{}" }
func (s *JSONCmdClass) GetSource() any          { return s.source }
func (s *JSONCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "setErr":
		return s.setErr, true
	case "err":
		return s.err, true
	case "val":
		return s.val, true
	case "expanded":
		return s.expanded, true
	case "fullName":
		return s.fullName, true
	}
	return nil, false
}

func (s *JSONCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.string,
		s.val,
		s.args,
		s.err,
		s.fullName,
		s.name,
		s.result,
		s.setErr,
		s.expanded,
		s.setFirstKeyPos,
		s.setVal,
	}
}

func (s *JSONCmdClass) GetConstruct() data.Method { return nil }

func (s *JSONCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *JSONCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *JSONCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
