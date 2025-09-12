package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewDurationCmdClass() data.ClassStmt {
	return &DurationCmdClass{
		source:         nil,
		args:           &DurationCmdArgsMethod{source: nil},
		setErr:         &DurationCmdSetErrMethod{source: nil},
		setFirstKeyPos: &DurationCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &DurationCmdSetValMethod{source: nil},
		val:            &DurationCmdValMethod{source: nil},
		name:           &DurationCmdNameMethod{source: nil},
		fullName:       &DurationCmdFullNameMethod{source: nil},
		result:         &DurationCmdResultMethod{source: nil},
		err:            &DurationCmdErrMethod{source: nil},
		string:         &DurationCmdStringMethod{source: nil},
	}
}

func NewDurationCmdClassFrom(source *v9src.DurationCmd) data.ClassStmt {
	return &DurationCmdClass{
		source:         source,
		args:           &DurationCmdArgsMethod{source: source},
		setFirstKeyPos: &DurationCmdSetFirstKeyPosMethod{source: source},
		err:            &DurationCmdErrMethod{source: source},
		fullName:       &DurationCmdFullNameMethod{source: source},
		setErr:         &DurationCmdSetErrMethod{source: source},
		setVal:         &DurationCmdSetValMethod{source: source},
		string:         &DurationCmdStringMethod{source: source},
		val:            &DurationCmdValMethod{source: source},
		result:         &DurationCmdResultMethod{source: source},
		name:           &DurationCmdNameMethod{source: source},
	}
}

type DurationCmdClass struct {
	node.Node
	source         *v9src.DurationCmd
	setErr         data.Method
	string         data.Method
	val            data.Method
	result         data.Method
	setVal         data.Method
	err            data.Method
	fullName       data.Method
	setFirstKeyPos data.Method
	args           data.Method
	name           data.Method
}

func (s *DurationCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewDurationCmdClassFrom(&v9src.DurationCmd{}), ctx.CreateBaseContext()), nil
}

func (s *DurationCmdClass) GetName() string         { return "redis\\DurationCmd" }
func (s *DurationCmdClass) GetExtend() *string      { return nil }
func (s *DurationCmdClass) GetImplements() []string { return nil }
func (s *DurationCmdClass) AsString() string        { return "DurationCmd{}" }
func (s *DurationCmdClass) GetSource() any          { return s.source }
func (s *DurationCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	case "string":
		return s.string, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *DurationCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.string,
		s.args,
		s.result,
		s.setErr,
		s.setFirstKeyPos,
		s.val,
		s.err,
		s.fullName,
		s.name,
	}
}

func (s *DurationCmdClass) GetConstruct() data.Method { return nil }

func (s *DurationCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *DurationCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *DurationCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
