package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTimeCmdClass() data.ClassStmt {
	return &TimeCmdClass{
		source:         nil,
		args:           &TimeCmdArgsMethod{source: nil},
		fullName:       &TimeCmdFullNameMethod{source: nil},
		setVal:         &TimeCmdSetValMethod{source: nil},
		setErr:         &TimeCmdSetErrMethod{source: nil},
		val:            &TimeCmdValMethod{source: nil},
		string:         &TimeCmdStringMethod{source: nil},
		err:            &TimeCmdErrMethod{source: nil},
		name:           &TimeCmdNameMethod{source: nil},
		result:         &TimeCmdResultMethod{source: nil},
		setFirstKeyPos: &TimeCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewTimeCmdClassFrom(source *v9src.TimeCmd) data.ClassStmt {
	return &TimeCmdClass{
		source:         source,
		name:           &TimeCmdNameMethod{source: source},
		args:           &TimeCmdArgsMethod{source: source},
		err:            &TimeCmdErrMethod{source: source},
		setVal:         &TimeCmdSetValMethod{source: source},
		result:         &TimeCmdResultMethod{source: source},
		setErr:         &TimeCmdSetErrMethod{source: source},
		setFirstKeyPos: &TimeCmdSetFirstKeyPosMethod{source: source},
		string:         &TimeCmdStringMethod{source: source},
		val:            &TimeCmdValMethod{source: source},
		fullName:       &TimeCmdFullNameMethod{source: source},
	}
}

type TimeCmdClass struct {
	node.Node
	source         *v9src.TimeCmd
	string         data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	val            data.Method
	args           data.Method
	err            data.Method
	setVal         data.Method
	result         data.Method
}

func (s *TimeCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTimeCmdClassFrom(&v9src.TimeCmd{}), ctx.CreateBaseContext()), nil
}

func (s *TimeCmdClass) GetName() string         { return "redis\\TimeCmd" }
func (s *TimeCmdClass) GetExtend() *string      { return nil }
func (s *TimeCmdClass) GetImplements() []string { return nil }
func (s *TimeCmdClass) AsString() string        { return "TimeCmd{}" }
func (s *TimeCmdClass) GetSource() any          { return s.source }
func (s *TimeCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "fullName":
		return s.fullName, true
	case "val":
		return s.val, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	}
	return nil, false
}

func (s *TimeCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setFirstKeyPos,
		s.string,
		s.fullName,
		s.name,
		s.setVal,
		s.args,
		s.setErr,
		s.val,
		s.err,
		s.result,
	}
}

func (s *TimeCmdClass) GetConstruct() data.Method { return nil }

func (s *TimeCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TimeCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TimeCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
