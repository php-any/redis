package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCommandsInfoCmdClass() data.ClassStmt {
	return &CommandsInfoCmdClass{
		source:         nil,
		setFirstKeyPos: &CommandsInfoCmdSetFirstKeyPosMethod{source: nil},
		setVal:         &CommandsInfoCmdSetValMethod{source: nil},
		err:            &CommandsInfoCmdErrMethod{source: nil},
		name:           &CommandsInfoCmdNameMethod{source: nil},
		setErr:         &CommandsInfoCmdSetErrMethod{source: nil},
		string:         &CommandsInfoCmdStringMethod{source: nil},
		result:         &CommandsInfoCmdResultMethod{source: nil},
		val:            &CommandsInfoCmdValMethod{source: nil},
		args:           &CommandsInfoCmdArgsMethod{source: nil},
		fullName:       &CommandsInfoCmdFullNameMethod{source: nil},
	}
}

func NewCommandsInfoCmdClassFrom(source *v9src.CommandsInfoCmd) data.ClassStmt {
	return &CommandsInfoCmdClass{
		source:         source,
		setFirstKeyPos: &CommandsInfoCmdSetFirstKeyPosMethod{source: source},
		err:            &CommandsInfoCmdErrMethod{source: source},
		setVal:         &CommandsInfoCmdSetValMethod{source: source},
		string:         &CommandsInfoCmdStringMethod{source: source},
		fullName:       &CommandsInfoCmdFullNameMethod{source: source},
		result:         &CommandsInfoCmdResultMethod{source: source},
		setErr:         &CommandsInfoCmdSetErrMethod{source: source},
		args:           &CommandsInfoCmdArgsMethod{source: source},
		name:           &CommandsInfoCmdNameMethod{source: source},
		val:            &CommandsInfoCmdValMethod{source: source},
	}
}

type CommandsInfoCmdClass struct {
	node.Node
	source         *v9src.CommandsInfoCmd
	result         data.Method
	setErr         data.Method
	string         data.Method
	setVal         data.Method
	val            data.Method
	args           data.Method
	fullName       data.Method
	name           data.Method
	err            data.Method
	setFirstKeyPos data.Method
}

func (s *CommandsInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCommandsInfoCmdClassFrom(&v9src.CommandsInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *CommandsInfoCmdClass) GetName() string         { return "redis\\CommandsInfoCmd" }
func (s *CommandsInfoCmdClass) GetExtend() *string      { return nil }
func (s *CommandsInfoCmdClass) GetImplements() []string { return nil }
func (s *CommandsInfoCmdClass) AsString() string        { return "CommandsInfoCmd{}" }
func (s *CommandsInfoCmdClass) GetSource() any          { return s.source }
func (s *CommandsInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "fullName":
		return s.fullName, true
	}
	return nil, false
}

func (s *CommandsInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setVal,
		s.name,
		s.string,
		s.fullName,
		s.result,
		s.setFirstKeyPos,
		s.val,
		s.args,
		s.err,
		s.setErr,
	}
}

func (s *CommandsInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *CommandsInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *CommandsInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *CommandsInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
