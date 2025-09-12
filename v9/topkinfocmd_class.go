package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTopKInfoCmdClass() data.ClassStmt {
	return &TopKInfoCmdClass{
		source:         nil,
		string:         &TopKInfoCmdStringMethod{source: nil},
		setErr:         &TopKInfoCmdSetErrMethod{source: nil},
		name:           &TopKInfoCmdNameMethod{source: nil},
		args:           &TopKInfoCmdArgsMethod{source: nil},
		fullName:       &TopKInfoCmdFullNameMethod{source: nil},
		setVal:         &TopKInfoCmdSetValMethod{source: nil},
		val:            &TopKInfoCmdValMethod{source: nil},
		err:            &TopKInfoCmdErrMethod{source: nil},
		result:         &TopKInfoCmdResultMethod{source: nil},
		setFirstKeyPos: &TopKInfoCmdSetFirstKeyPosMethod{source: nil},
	}
}

func NewTopKInfoCmdClassFrom(source *v9src.TopKInfoCmd) data.ClassStmt {
	return &TopKInfoCmdClass{
		source:         source,
		setVal:         &TopKInfoCmdSetValMethod{source: source},
		fullName:       &TopKInfoCmdFullNameMethod{source: source},
		name:           &TopKInfoCmdNameMethod{source: source},
		setFirstKeyPos: &TopKInfoCmdSetFirstKeyPosMethod{source: source},
		err:            &TopKInfoCmdErrMethod{source: source},
		string:         &TopKInfoCmdStringMethod{source: source},
		val:            &TopKInfoCmdValMethod{source: source},
		args:           &TopKInfoCmdArgsMethod{source: source},
		result:         &TopKInfoCmdResultMethod{source: source},
		setErr:         &TopKInfoCmdSetErrMethod{source: source},
	}
}

type TopKInfoCmdClass struct {
	node.Node
	source         *v9src.TopKInfoCmd
	fullName       data.Method
	name           data.Method
	result         data.Method
	setErr         data.Method
	err            data.Method
	args           data.Method
	setFirstKeyPos data.Method
	setVal         data.Method
	string         data.Method
	val            data.Method
}

func (s *TopKInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTopKInfoCmdClassFrom(&v9src.TopKInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *TopKInfoCmdClass) GetName() string         { return "redis\\TopKInfoCmd" }
func (s *TopKInfoCmdClass) GetExtend() *string      { return nil }
func (s *TopKInfoCmdClass) GetImplements() []string { return nil }
func (s *TopKInfoCmdClass) AsString() string        { return "TopKInfoCmd{}" }
func (s *TopKInfoCmdClass) GetSource() any          { return s.source }
func (s *TopKInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "err":
		return s.err, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *TopKInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.string,
		s.args,
		s.result,
		s.val,
		s.setFirstKeyPos,
		s.setVal,
		s.fullName,
		s.name,
		s.err,
	}
}

func (s *TopKInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *TopKInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *TopKInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *TopKInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
