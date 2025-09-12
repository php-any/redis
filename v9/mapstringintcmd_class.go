package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMapStringIntCmdClass() data.ClassStmt {
	return &MapStringIntCmdClass{
		source:         nil,
		fullName:       &MapStringIntCmdFullNameMethod{source: nil},
		name:           &MapStringIntCmdNameMethod{source: nil},
		result:         &MapStringIntCmdResultMethod{source: nil},
		setErr:         &MapStringIntCmdSetErrMethod{source: nil},
		val:            &MapStringIntCmdValMethod{source: nil},
		setFirstKeyPos: &MapStringIntCmdSetFirstKeyPosMethod{source: nil},
		args:           &MapStringIntCmdArgsMethod{source: nil},
		err:            &MapStringIntCmdErrMethod{source: nil},
		setVal:         &MapStringIntCmdSetValMethod{source: nil},
		string:         &MapStringIntCmdStringMethod{source: nil},
	}
}

func NewMapStringIntCmdClassFrom(source *v9src.MapStringIntCmd) data.ClassStmt {
	return &MapStringIntCmdClass{
		source:         source,
		err:            &MapStringIntCmdErrMethod{source: source},
		result:         &MapStringIntCmdResultMethod{source: source},
		setFirstKeyPos: &MapStringIntCmdSetFirstKeyPosMethod{source: source},
		string:         &MapStringIntCmdStringMethod{source: source},
		args:           &MapStringIntCmdArgsMethod{source: source},
		name:           &MapStringIntCmdNameMethod{source: source},
		setVal:         &MapStringIntCmdSetValMethod{source: source},
		val:            &MapStringIntCmdValMethod{source: source},
		fullName:       &MapStringIntCmdFullNameMethod{source: source},
		setErr:         &MapStringIntCmdSetErrMethod{source: source},
	}
}

type MapStringIntCmdClass struct {
	node.Node
	source         *v9src.MapStringIntCmd
	setVal         data.Method
	string         data.Method
	args           data.Method
	err            data.Method
	fullName       data.Method
	result         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	name           data.Method
	setErr         data.Method
}

func (s *MapStringIntCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMapStringIntCmdClassFrom(&v9src.MapStringIntCmd{}), ctx.CreateBaseContext()), nil
}

func (s *MapStringIntCmdClass) GetName() string         { return "redis\\MapStringIntCmd" }
func (s *MapStringIntCmdClass) GetExtend() *string      { return nil }
func (s *MapStringIntCmdClass) GetImplements() []string { return nil }
func (s *MapStringIntCmdClass) AsString() string        { return "MapStringIntCmd{}" }
func (s *MapStringIntCmdClass) GetSource() any          { return s.source }
func (s *MapStringIntCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	}
	return nil, false
}

func (s *MapStringIntCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.fullName,
		s.name,
		s.setErr,
		s.setVal,
		s.result,
		s.string,
		s.val,
		s.args,
		s.setFirstKeyPos,
		s.err,
	}
}

func (s *MapStringIntCmdClass) GetConstruct() data.Method { return nil }

func (s *MapStringIntCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *MapStringIntCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *MapStringIntCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
