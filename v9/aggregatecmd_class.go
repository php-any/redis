package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewAggregateCmdClass() data.ClassStmt {
	return &AggregateCmdClass{
		source:         nil,
		args:           &AggregateCmdArgsMethod{source: nil},
		result:         &AggregateCmdResultMethod{source: nil},
		setErr:         &AggregateCmdSetErrMethod{source: nil},
		val:            &AggregateCmdValMethod{source: nil},
		err:            &AggregateCmdErrMethod{source: nil},
		rawResult:      &AggregateCmdRawResultMethod{source: nil},
		fullName:       &AggregateCmdFullNameMethod{source: nil},
		setFirstKeyPos: &AggregateCmdSetFirstKeyPosMethod{source: nil},
		string:         &AggregateCmdStringMethod{source: nil},
		name:           &AggregateCmdNameMethod{source: nil},
		rawVal:         &AggregateCmdRawValMethod{source: nil},
		setVal:         &AggregateCmdSetValMethod{source: nil},
	}
}

func NewAggregateCmdClassFrom(source *v9src.AggregateCmd) data.ClassStmt {
	return &AggregateCmdClass{
		source:         source,
		err:            &AggregateCmdErrMethod{source: source},
		setFirstKeyPos: &AggregateCmdSetFirstKeyPosMethod{source: source},
		fullName:       &AggregateCmdFullNameMethod{source: source},
		setErr:         &AggregateCmdSetErrMethod{source: source},
		val:            &AggregateCmdValMethod{source: source},
		args:           &AggregateCmdArgsMethod{source: source},
		result:         &AggregateCmdResultMethod{source: source},
		string:         &AggregateCmdStringMethod{source: source},
		name:           &AggregateCmdNameMethod{source: source},
		rawResult:      &AggregateCmdRawResultMethod{source: source},
		rawVal:         &AggregateCmdRawValMethod{source: source},
		setVal:         &AggregateCmdSetValMethod{source: source},
	}
}

type AggregateCmdClass struct {
	node.Node
	source         *v9src.AggregateCmd
	name           data.Method
	rawVal         data.Method
	string         data.Method
	val            data.Method
	err            data.Method
	rawResult      data.Method
	setVal         data.Method
	args           data.Method
	fullName       data.Method
	result         data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
}

func (s *AggregateCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewAggregateCmdClassFrom(&v9src.AggregateCmd{}), ctx.CreateBaseContext()), nil
}

func (s *AggregateCmdClass) GetName() string         { return "redis\\AggregateCmd" }
func (s *AggregateCmdClass) GetExtend() *string      { return nil }
func (s *AggregateCmdClass) GetImplements() []string { return nil }
func (s *AggregateCmdClass) AsString() string        { return "AggregateCmd{}" }
func (s *AggregateCmdClass) GetSource() any          { return s.source }
func (s *AggregateCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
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
	case "rawVal":
		return s.rawVal, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "args":
		return s.args, true
	case "rawResult":
		return s.rawResult, true
	}
	return nil, false
}

func (s *AggregateCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.rawResult,
		s.rawVal,
		s.args,
		s.err,
		s.fullName,
		s.result,
		s.name,
		s.setErr,
		s.setVal,
		s.string,
		s.setFirstKeyPos,
		s.val,
	}
}

func (s *AggregateCmdClass) GetConstruct() data.Method { return nil }

func (s *AggregateCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *AggregateCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *AggregateCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
