package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewMonitorCmdClass() data.ClassStmt {
	return &MonitorCmdClass{
		source:         nil,
		name:           &MonitorCmdNameMethod{source: nil},
		setErr:         &MonitorCmdSetErrMethod{source: nil},
		setFirstKeyPos: &MonitorCmdSetFirstKeyPosMethod{source: nil},
		stop:           &MonitorCmdStopMethod{source: nil},
		err:            &MonitorCmdErrMethod{source: nil},
		args:           &MonitorCmdArgsMethod{source: nil},
		start:          &MonitorCmdStartMethod{source: nil},
		string:         &MonitorCmdStringMethod{source: nil},
		fullName:       &MonitorCmdFullNameMethod{source: nil},
	}
}

func NewMonitorCmdClassFrom(source *v9src.MonitorCmd) data.ClassStmt {
	return &MonitorCmdClass{
		source:         source,
		args:           &MonitorCmdArgsMethod{source: source},
		name:           &MonitorCmdNameMethod{source: source},
		setErr:         &MonitorCmdSetErrMethod{source: source},
		start:          &MonitorCmdStartMethod{source: source},
		stop:           &MonitorCmdStopMethod{source: source},
		string:         &MonitorCmdStringMethod{source: source},
		err:            &MonitorCmdErrMethod{source: source},
		fullName:       &MonitorCmdFullNameMethod{source: source},
		setFirstKeyPos: &MonitorCmdSetFirstKeyPosMethod{source: source},
	}
}

type MonitorCmdClass struct {
	node.Node
	source         *v9src.MonitorCmd
	setErr         data.Method
	start          data.Method
	args           data.Method
	string         data.Method
	err            data.Method
	setFirstKeyPos data.Method
	name           data.Method
	stop           data.Method
	fullName       data.Method
}

func (s *MonitorCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewMonitorCmdClassFrom(&v9src.MonitorCmd{}), ctx.CreateBaseContext()), nil
}

func (s *MonitorCmdClass) GetName() string         { return "redis\\MonitorCmd" }
func (s *MonitorCmdClass) GetExtend() *string      { return nil }
func (s *MonitorCmdClass) GetImplements() []string { return nil }
func (s *MonitorCmdClass) AsString() string        { return "MonitorCmd{}" }
func (s *MonitorCmdClass) GetSource() any          { return s.source }
func (s *MonitorCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	case "stop":
		return s.stop, true
	case "args":
		return s.args, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "start":
		return s.start, true
	case "string":
		return s.string, true
	case "fullName":
		return s.fullName, true
	case "setErr":
		return s.setErr, true
	}
	return nil, false
}

func (s *MonitorCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.name,
		s.setErr,
		s.string,
		s.err,
		s.start,
		s.args,
		s.fullName,
		s.setFirstKeyPos,
		s.stop,
	}
}

func (s *MonitorCmdClass) GetConstruct() data.Method { return nil }

func (s *MonitorCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *MonitorCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *MonitorCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
