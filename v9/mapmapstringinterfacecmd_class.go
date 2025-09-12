package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMapMapStringInterfaceCmdClass() data.ClassStmt {
	return &MapMapStringInterfaceCmdClass{
		source:         nil,
		args:           &MapMapStringInterfaceCmdArgsMethod{source: nil},
		result:         &MapMapStringInterfaceCmdResultMethod{source: nil},
		val:            &MapMapStringInterfaceCmdValMethod{source: nil},
		fullName:       &MapMapStringInterfaceCmdFullNameMethod{source: nil},
		name:           &MapMapStringInterfaceCmdNameMethod{source: nil},
		string:         &MapMapStringInterfaceCmdStringMethod{source: nil},
		err:            &MapMapStringInterfaceCmdErrMethod{source: nil},
		setErr:         &MapMapStringInterfaceCmdSetErrMethod{source: nil},
		setFirstKeyPos: &MapMapStringInterfaceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &MapMapStringInterfaceCmdSetValMethod{source: nil},
	}
}

func NewMapMapStringInterfaceCmdClassFrom(source *v9src.MapMapStringInterfaceCmd) data.ClassStmt {
	return &MapMapStringInterfaceCmdClass{
		source:         source,
		setFirstKeyPos: &MapMapStringInterfaceCmdSetFirstKeyPosMethod{source: source},
		string:         &MapMapStringInterfaceCmdStringMethod{source: source},
		setVal:         &MapMapStringInterfaceCmdSetValMethod{source: source},
		result:         &MapMapStringInterfaceCmdResultMethod{source: source},
		setErr:         &MapMapStringInterfaceCmdSetErrMethod{source: source},
		val:            &MapMapStringInterfaceCmdValMethod{source: source},
		fullName:       &MapMapStringInterfaceCmdFullNameMethod{source: source},
		args:           &MapMapStringInterfaceCmdArgsMethod{source: source},
		err:            &MapMapStringInterfaceCmdErrMethod{source: source},
		name:           &MapMapStringInterfaceCmdNameMethod{source: source},
	}
}

type MapMapStringInterfaceCmdClass struct {
	node.Node
	source         *v9src.MapMapStringInterfaceCmd
	err            data.Method
	name           data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
	string         data.Method
	args           data.Method
	fullName       data.Method
	result         data.Method
	setErr         data.Method
	val            data.Method
}

func (s *MapMapStringInterfaceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMapMapStringInterfaceCmdClassFrom(&v9src.MapMapStringInterfaceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *MapMapStringInterfaceCmdClass) GetName() string         { return "redis\\MapMapStringInterfaceCmd" }
func (s *MapMapStringInterfaceCmdClass) GetExtend() *string      { return nil }
func (s *MapMapStringInterfaceCmdClass) GetImplements() []string { return nil }
func (s *MapMapStringInterfaceCmdClass) AsString() string        { return "MapMapStringInterfaceCmd{}" }
func (s *MapMapStringInterfaceCmdClass) GetSource() any          { return s.source }
func (s *MapMapStringInterfaceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "setVal":
		return s.setVal, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *MapMapStringInterfaceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.err,
		s.result,
		s.string,
		s.setFirstKeyPos,
		s.val,
		s.args,
		s.fullName,
		s.name,
		s.setVal,
	}
}

func (s *MapMapStringInterfaceCmdClass) GetConstruct() data.Method { return nil }

func (s *MapMapStringInterfaceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *MapMapStringInterfaceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *MapMapStringInterfaceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
