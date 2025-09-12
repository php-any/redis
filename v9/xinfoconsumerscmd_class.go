package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewXInfoConsumersCmdClass() data.ClassStmt {
	return &XInfoConsumersCmdClass{
		source:         nil,
		setVal:         &XInfoConsumersCmdSetValMethod{source: nil},
		args:           &XInfoConsumersCmdArgsMethod{source: nil},
		fullName:       &XInfoConsumersCmdFullNameMethod{source: nil},
		setErr:         &XInfoConsumersCmdSetErrMethod{source: nil},
		setFirstKeyPos: &XInfoConsumersCmdSetFirstKeyPosMethod{source: nil},
		string:         &XInfoConsumersCmdStringMethod{source: nil},
		result:         &XInfoConsumersCmdResultMethod{source: nil},
		val:            &XInfoConsumersCmdValMethod{source: nil},
		err:            &XInfoConsumersCmdErrMethod{source: nil},
		name:           &XInfoConsumersCmdNameMethod{source: nil},
	}
}

func NewXInfoConsumersCmdClassFrom(source *v9src.XInfoConsumersCmd) data.ClassStmt {
	return &XInfoConsumersCmdClass{
		source:         source,
		result:         &XInfoConsumersCmdResultMethod{source: source},
		setVal:         &XInfoConsumersCmdSetValMethod{source: source},
		fullName:       &XInfoConsumersCmdFullNameMethod{source: source},
		string:         &XInfoConsumersCmdStringMethod{source: source},
		setErr:         &XInfoConsumersCmdSetErrMethod{source: source},
		setFirstKeyPos: &XInfoConsumersCmdSetFirstKeyPosMethod{source: source},
		val:            &XInfoConsumersCmdValMethod{source: source},
		args:           &XInfoConsumersCmdArgsMethod{source: source},
		err:            &XInfoConsumersCmdErrMethod{source: source},
		name:           &XInfoConsumersCmdNameMethod{source: source},
	}
}

type XInfoConsumersCmdClass struct {
	node.Node
	source         *v9src.XInfoConsumersCmd
	name           data.Method
	setErr         data.Method
	setVal         data.Method
	string         data.Method
	fullName       data.Method
	args           data.Method
	err            data.Method
	result         data.Method
	val            data.Method
	setFirstKeyPos data.Method
}

func (s *XInfoConsumersCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewXInfoConsumersCmdClassFrom(&v9src.XInfoConsumersCmd{}), ctx.CreateBaseContext()), nil
}

func (s *XInfoConsumersCmdClass) GetName() string         { return "redis\\XInfoConsumersCmd" }
func (s *XInfoConsumersCmdClass) GetExtend() *string      { return nil }
func (s *XInfoConsumersCmdClass) GetImplements() []string { return nil }
func (s *XInfoConsumersCmdClass) AsString() string        { return "XInfoConsumersCmd{}" }
func (s *XInfoConsumersCmdClass) GetSource() any          { return s.source }
func (s *XInfoConsumersCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "string":
		return s.string, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "name":
		return s.name, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	}
	return nil, false
}

func (s *XInfoConsumersCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.args,
		s.setErr,
		s.setVal,
		s.string,
		s.fullName,
		s.val,
		s.name,
		s.setFirstKeyPos,
		s.err,
	}
}

func (s *XInfoConsumersCmdClass) GetConstruct() data.Method { return nil }

func (s *XInfoConsumersCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *XInfoConsumersCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *XInfoConsumersCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
