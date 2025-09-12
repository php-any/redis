package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSearchCmdClass() data.ClassStmt {
	return &FTSearchCmdClass{
		source:         nil,
		result:         &FTSearchCmdResultMethod{source: nil},
		args:           &FTSearchCmdArgsMethod{source: nil},
		name:           &FTSearchCmdNameMethod{source: nil},
		setFirstKeyPos: &FTSearchCmdSetFirstKeyPosMethod{source: nil},
		val:            &FTSearchCmdValMethod{source: nil},
		err:            &FTSearchCmdErrMethod{source: nil},
		fullName:       &FTSearchCmdFullNameMethod{source: nil},
		rawVal:         &FTSearchCmdRawValMethod{source: nil},
		setErr:         &FTSearchCmdSetErrMethod{source: nil},
		string:         &FTSearchCmdStringMethod{source: nil},
		rawResult:      &FTSearchCmdRawResultMethod{source: nil},
		setVal:         &FTSearchCmdSetValMethod{source: nil},
	}
}

func NewFTSearchCmdClassFrom(source *v9src.FTSearchCmd) data.ClassStmt {
	return &FTSearchCmdClass{
		source:         source,
		val:            &FTSearchCmdValMethod{source: source},
		rawVal:         &FTSearchCmdRawValMethod{source: source},
		setErr:         &FTSearchCmdSetErrMethod{source: source},
		setVal:         &FTSearchCmdSetValMethod{source: source},
		args:           &FTSearchCmdArgsMethod{source: source},
		setFirstKeyPos: &FTSearchCmdSetFirstKeyPosMethod{source: source},
		rawResult:      &FTSearchCmdRawResultMethod{source: source},
		string:         &FTSearchCmdStringMethod{source: source},
		err:            &FTSearchCmdErrMethod{source: source},
		fullName:       &FTSearchCmdFullNameMethod{source: source},
		name:           &FTSearchCmdNameMethod{source: source},
		result:         &FTSearchCmdResultMethod{source: source},
	}
}

type FTSearchCmdClass struct {
	node.Node
	source         *v9src.FTSearchCmd
	val            data.Method
	args           data.Method
	err            data.Method
	rawResult      data.Method
	setVal         data.Method
	string         data.Method
	rawVal         data.Method
	result         data.Method
	setFirstKeyPos data.Method
	fullName       data.Method
	name           data.Method
	setErr         data.Method
}

func (s *FTSearchCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSearchCmdClassFrom(&v9src.FTSearchCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FTSearchCmdClass) GetName() string         { return "redis\\FTSearchCmd" }
func (s *FTSearchCmdClass) GetExtend() *string      { return nil }
func (s *FTSearchCmdClass) GetImplements() []string { return nil }
func (s *FTSearchCmdClass) AsString() string        { return "FTSearchCmd{}" }
func (s *FTSearchCmdClass) GetSource() any          { return s.source }
func (s *FTSearchCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "rawResult":
		return s.rawResult, true
	case "rawVal":
		return s.rawVal, true
	case "setErr":
		return s.setErr, true
	case "args":
		return s.args, true
	case "fullName":
		return s.fullName, true
	case "string":
		return s.string, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *FTSearchCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.rawVal,
		s.string,
		s.name,
		s.rawResult,
		s.result,
		s.val,
		s.args,
		s.setErr,
		s.setFirstKeyPos,
		s.setVal,
		s.err,
		s.fullName,
	}
}

func (s *FTSearchCmdClass) GetConstruct() data.Method { return nil }

func (s *FTSearchCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSearchCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FTSearchCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
