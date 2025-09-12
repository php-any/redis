package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMapStringInterfaceCmdClass() data.ClassStmt {
	return &MapStringInterfaceCmdClass{
		source:         nil,
		fullName:       &MapStringInterfaceCmdFullNameMethod{source: nil},
		result:         &MapStringInterfaceCmdResultMethod{source: nil},
		args:           &MapStringInterfaceCmdArgsMethod{source: nil},
		setFirstKeyPos: &MapStringInterfaceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &MapStringInterfaceCmdSetValMethod{source: nil},
		string:         &MapStringInterfaceCmdStringMethod{source: nil},
		val:            &MapStringInterfaceCmdValMethod{source: nil},
		err:            &MapStringInterfaceCmdErrMethod{source: nil},
		name:           &MapStringInterfaceCmdNameMethod{source: nil},
		setErr:         &MapStringInterfaceCmdSetErrMethod{source: nil},
	}
}

func NewMapStringInterfaceCmdClassFrom(source *v9src.MapStringInterfaceCmd) data.ClassStmt {
	return &MapStringInterfaceCmdClass{
		source:         source,
		result:         &MapStringInterfaceCmdResultMethod{source: source},
		string:         &MapStringInterfaceCmdStringMethod{source: source},
		fullName:       &MapStringInterfaceCmdFullNameMethod{source: source},
		name:           &MapStringInterfaceCmdNameMethod{source: source},
		setErr:         &MapStringInterfaceCmdSetErrMethod{source: source},
		setVal:         &MapStringInterfaceCmdSetValMethod{source: source},
		err:            &MapStringInterfaceCmdErrMethod{source: source},
		setFirstKeyPos: &MapStringInterfaceCmdSetFirstKeyPosMethod{source: source},
		val:            &MapStringInterfaceCmdValMethod{source: source},
		args:           &MapStringInterfaceCmdArgsMethod{source: source},
	}
}

type MapStringInterfaceCmdClass struct {
	node.Node
	source         *v9src.MapStringInterfaceCmd
	setErr         data.Method
	string         data.Method
	val            data.Method
	args           data.Method
	setFirstKeyPos data.Method
	err            data.Method
	fullName       data.Method
	name           data.Method
	result         data.Method
	setVal         data.Method
}

func (s *MapStringInterfaceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMapStringInterfaceCmdClassFrom(&v9src.MapStringInterfaceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *MapStringInterfaceCmdClass) GetName() string         { return "redis\\MapStringInterfaceCmd" }
func (s *MapStringInterfaceCmdClass) GetExtend() *string      { return nil }
func (s *MapStringInterfaceCmdClass) GetImplements() []string { return nil }
func (s *MapStringInterfaceCmdClass) AsString() string        { return "MapStringInterfaceCmd{}" }
func (s *MapStringInterfaceCmdClass) GetSource() any          { return s.source }
func (s *MapStringInterfaceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *MapStringInterfaceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.err,
		s.val,
		s.fullName,
		s.name,
		s.setFirstKeyPos,
		s.setVal,
		s.string,
		s.args,
		s.result,
	}
}

func (s *MapStringInterfaceCmdClass) GetConstruct() data.Method { return nil }

func (s *MapStringInterfaceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *MapStringInterfaceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *MapStringInterfaceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
