package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMapStringStringCmdClass() data.ClassStmt {
	return &MapStringStringCmdClass{
		source:         nil,
		setVal:         &MapStringStringCmdSetValMethod{source: nil},
		result:         &MapStringStringCmdResultMethod{source: nil},
		err:            &MapStringStringCmdErrMethod{source: nil},
		string:         &MapStringStringCmdStringMethod{source: nil},
		val:            &MapStringStringCmdValMethod{source: nil},
		args:           &MapStringStringCmdArgsMethod{source: nil},
		fullName:       &MapStringStringCmdFullNameMethod{source: nil},
		name:           &MapStringStringCmdNameMethod{source: nil},
		scan:           &MapStringStringCmdScanMethod{source: nil},
		setErr:         &MapStringStringCmdSetErrMethod{source: nil},
		setFirstKeyPos: &MapStringStringCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewMapStringStringCmdClassFrom(source *v9src.MapStringStringCmd) data.ClassStmt {
	return &MapStringStringCmdClass{
		source:         source,
		result:         &MapStringStringCmdResultMethod{source: source},
		setErr:         &MapStringStringCmdSetErrMethod{source: source},
		setVal:         &MapStringStringCmdSetValMethod{source: source},
		name:           &MapStringStringCmdNameMethod{source: source},
		string:         &MapStringStringCmdStringMethod{source: source},
		fullName:       &MapStringStringCmdFullNameMethod{source: source},
		setFirstKeyPos: &MapStringStringCmdSetFirstKeyPosMethod{source: source},
		args:           &MapStringStringCmdArgsMethod{source: source},
		scan:           &MapStringStringCmdScanMethod{source: source},
		val:            &MapStringStringCmdValMethod{source: source},
		err:            &MapStringStringCmdErrMethod{source: source},
	}
}

type MapStringStringCmdClass struct {
	node.Node
	source         *v9src.MapStringStringCmd
	args           data.Method
	result         data.Method
	scan           data.Method
	setFirstKeyPos data.Method
	string         data.Method
	val            data.Method
	err            data.Method
	fullName       data.Method
	setErr         data.Method
	name           data.Method
	setVal         data.Method
}

func (s *MapStringStringCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMapStringStringCmdClassFrom(&v9src.MapStringStringCmd{}), ctx.CreateBaseContext()), nil
}

func (s *MapStringStringCmdClass) GetName() string         { return "redis\\MapStringStringCmd" }
func (s *MapStringStringCmdClass) GetExtend() *string      { return nil }
func (s *MapStringStringCmdClass) GetImplements() []string { return nil }
func (s *MapStringStringCmdClass) AsString() string        { return "MapStringStringCmd{}" }
func (s *MapStringStringCmdClass) GetSource() any          { return s.source }
func (s *MapStringStringCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "scan":
		return s.scan, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *MapStringStringCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.scan,
		s.string,
		s.name,
		s.result,
		s.args,
		s.err,
		s.setErr,
		s.setFirstKeyPos,
		s.val,
		s.fullName,
	}
}

func (s *MapStringStringCmdClass) GetConstruct() data.Method { return nil }

func (s *MapStringStringCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *MapStringStringCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *MapStringStringCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
