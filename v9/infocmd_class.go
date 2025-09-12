package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewInfoCmdClass() data.ClassStmt {
	return &InfoCmdClass{
		source:         nil,
		err:            &InfoCmdErrMethod{source: nil},
		fullName:       &InfoCmdFullNameMethod{source: nil},
		result:         &InfoCmdResultMethod{source: nil},
		val:            &InfoCmdValMethod{source: nil},
		args:           &InfoCmdArgsMethod{source: nil},
		setFirstKeyPos: &InfoCmdSetFirstKeyPosMethod{source: nil},
		name:           &InfoCmdNameMethod{source: nil},
		setErr:         &InfoCmdSetErrMethod{source: nil},
		setVal:         &InfoCmdSetValMethod{source: nil},
		string:         &InfoCmdStringMethod{source: nil},
		item:           &InfoCmdItemMethod{source: nil},
	}
}

func NewInfoCmdClassFrom(source *v9src.InfoCmd) data.ClassStmt {
	return &InfoCmdClass{
		source:         source,
		item:           &InfoCmdItemMethod{source: source},
		setFirstKeyPos: &InfoCmdSetFirstKeyPosMethod{source: source},
		setVal:         &InfoCmdSetValMethod{source: source},
		args:           &InfoCmdArgsMethod{source: source},
		err:            &InfoCmdErrMethod{source: source},
		string:         &InfoCmdStringMethod{source: source},
		val:            &InfoCmdValMethod{source: source},
		fullName:       &InfoCmdFullNameMethod{source: source},
		name:           &InfoCmdNameMethod{source: source},
		result:         &InfoCmdResultMethod{source: source},
		setErr:         &InfoCmdSetErrMethod{source: source},
	}
}

type InfoCmdClass struct {
	node.Node
	source         *v9src.InfoCmd
	setVal         data.Method
	args           data.Method
	fullName       data.Method
	item           data.Method
	name           data.Method
	setErr         data.Method
	string         data.Method
	val            data.Method
	err            data.Method
	result         data.Method
	setFirstKeyPos data.Method
}

func (s *InfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewInfoCmdClassFrom(&v9src.InfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *InfoCmdClass) GetName() string         { return "redis\\InfoCmd" }
func (s *InfoCmdClass) GetExtend() *string      { return nil }
func (s *InfoCmdClass) GetImplements() []string { return nil }
func (s *InfoCmdClass) AsString() string        { return "InfoCmd{}" }
func (s *InfoCmdClass) GetSource() any          { return s.source }
func (s *InfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "item":
		return s.item, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "args":
		return s.args, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *InfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.item,
		s.args,
		s.result,
		s.setErr,
		s.string,
		s.val,
		s.name,
		s.setFirstKeyPos,
		s.setVal,
		s.err,
		s.fullName,
	}
}

func (s *InfoCmdClass) GetConstruct() data.Method { return nil }

func (s *InfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *InfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *InfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
