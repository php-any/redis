package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMapStringSliceInterfaceCmdClass() data.ClassStmt {
	return &MapStringSliceInterfaceCmdClass{
		source:         nil,
		args:           &MapStringSliceInterfaceCmdArgsMethod{source: nil},
		err:            &MapStringSliceInterfaceCmdErrMethod{source: nil},
		string:         &MapStringSliceInterfaceCmdStringMethod{source: nil},
		val:            &MapStringSliceInterfaceCmdValMethod{source: nil},
		name:           &MapStringSliceInterfaceCmdNameMethod{source: nil},
		result:         &MapStringSliceInterfaceCmdResultMethod{source: nil},
		setFirstKeyPos: &MapStringSliceInterfaceCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &MapStringSliceInterfaceCmdSetValMethod{source: nil},
		fullName:       &MapStringSliceInterfaceCmdFullNameMethod{source: nil},
		setErr:         &MapStringSliceInterfaceCmdSetErrMethod{source: nil},
	}
}

func NewMapStringSliceInterfaceCmdClassFrom(source *v9src.MapStringSliceInterfaceCmd) data.ClassStmt {
	return &MapStringSliceInterfaceCmdClass{
		source:         source,
		fullName:       &MapStringSliceInterfaceCmdFullNameMethod{source: source},
		setFirstKeyPos: &MapStringSliceInterfaceCmdSetFirstKeyPosMethod{source: source},
		val:            &MapStringSliceInterfaceCmdValMethod{source: source},
		name:           &MapStringSliceInterfaceCmdNameMethod{source: source},
		setErr:         &MapStringSliceInterfaceCmdSetErrMethod{source: source},
		setVal:         &MapStringSliceInterfaceCmdSetValMethod{source: source},
		result:         &MapStringSliceInterfaceCmdResultMethod{source: source},
		string:         &MapStringSliceInterfaceCmdStringMethod{source: source},
		args:           &MapStringSliceInterfaceCmdArgsMethod{source: source},
		err:            &MapStringSliceInterfaceCmdErrMethod{source: source},
	}
}

type MapStringSliceInterfaceCmdClass struct {
	node.Node
	source         *v9src.MapStringSliceInterfaceCmd
	args           data.Method
	err            data.Method
	result         data.Method
	setErr         data.Method
	string         data.Method
	name           data.Method
	setVal         data.Method
	val            data.Method
	fullName       data.Method
	setFirstKeyPos data.Method
}

func (s *MapStringSliceInterfaceCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMapStringSliceInterfaceCmdClassFrom(&v9src.MapStringSliceInterfaceCmd{}), ctx.CreateBaseContext()), nil
}

func (s *MapStringSliceInterfaceCmdClass) GetName() string {
	return "redis\\MapStringSliceInterfaceCmd"
}
func (s *MapStringSliceInterfaceCmdClass) GetExtend() *string      { return nil }
func (s *MapStringSliceInterfaceCmdClass) GetImplements() []string { return nil }
func (s *MapStringSliceInterfaceCmdClass) AsString() string        { return "MapStringSliceInterfaceCmd{}" }
func (s *MapStringSliceInterfaceCmdClass) GetSource() any          { return s.source }
func (s *MapStringSliceInterfaceCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *MapStringSliceInterfaceCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.val,
		s.err,
		s.args,
		s.result,
		s.fullName,
		s.setErr,
		s.setFirstKeyPos,
		s.string,
		s.name,
	}
}

func (s *MapStringSliceInterfaceCmdClass) GetConstruct() data.Method { return nil }

func (s *MapStringSliceInterfaceCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *MapStringSliceInterfaceCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *MapStringSliceInterfaceCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
