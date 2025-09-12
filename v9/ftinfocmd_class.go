package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTInfoCmdClass() data.ClassStmt {
	return &FTInfoCmdClass{
		source:         nil,
		rawResult:      &FTInfoCmdRawResultMethod{source: nil},
		string:         &FTInfoCmdStringMethod{source: nil},
		fullName:       &FTInfoCmdFullNameMethod{source: nil},
		setErr:         &FTInfoCmdSetErrMethod{source: nil},
		rawVal:         &FTInfoCmdRawValMethod{source: nil},
		setVal:         &FTInfoCmdSetValMethod{source: nil},
		args:           &FTInfoCmdArgsMethod{source: nil},
		result:         &FTInfoCmdResultMethod{source: nil},
		setFirstKeyPos: &FTInfoCmdSetFirstKeyPosMethod{source: nil},
		val:            &FTInfoCmdValMethod{source: nil},
		err:            &FTInfoCmdErrMethod{source: nil},
		name:           &FTInfoCmdNameMethod{source: nil},
	}
}

func NewFTInfoCmdClassFrom(source *v9src.FTInfoCmd) data.ClassStmt {
	return &FTInfoCmdClass{
		source:         source,
		rawVal:         &FTInfoCmdRawValMethod{source: source},
		setVal:         &FTInfoCmdSetValMethod{source: source},
		val:            &FTInfoCmdValMethod{source: source},
		args:           &FTInfoCmdArgsMethod{source: source},
		fullName:       &FTInfoCmdFullNameMethod{source: source},
		result:         &FTInfoCmdResultMethod{source: source},
		setFirstKeyPos: &FTInfoCmdSetFirstKeyPosMethod{source: source},
		name:           &FTInfoCmdNameMethod{source: source},
		string:         &FTInfoCmdStringMethod{source: source},
		err:            &FTInfoCmdErrMethod{source: source},
		rawResult:      &FTInfoCmdRawResultMethod{source: source},
		setErr:         &FTInfoCmdSetErrMethod{source: source},
	}
}

type FTInfoCmdClass struct {
	node.Node
	source         *v9src.FTInfoCmd
	setFirstKeyPos data.Method
	setVal         data.Method
	name           data.Method
	rawResult      data.Method
	string         data.Method
	args           data.Method
	err            data.Method
	rawVal         data.Method
	setErr         data.Method
	val            data.Method
	fullName       data.Method
	result         data.Method
}

func (s *FTInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTInfoCmdClassFrom(&v9src.FTInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FTInfoCmdClass) GetName() string         { return "redis\\FTInfoCmd" }
func (s *FTInfoCmdClass) GetExtend() *string      { return nil }
func (s *FTInfoCmdClass) GetImplements() []string { return nil }
func (s *FTInfoCmdClass) AsString() string        { return "FTInfoCmd{}" }
func (s *FTInfoCmdClass) GetSource() any          { return s.source }
func (s *FTInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "setVal":
		return s.setVal, true
	case "fullName":
		return s.fullName, true
	case "rawVal":
		return s.rawVal, true
	case "result":
		return s.result, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "err":
		return s.err, true
	case "rawResult":
		return s.rawResult, true
	}
	return nil, false
}

func (s *FTInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.result,
		s.setFirstKeyPos,
		s.setVal,
		s.err,
		s.name,
		s.setErr,
		s.string,
		s.rawResult,
		s.rawVal,
		s.val,
		s.fullName,
		s.args,
	}
}

func (s *FTInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *FTInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FTInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
