package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTSpellCheckCmdClass() data.ClassStmt {
	return &FTSpellCheckCmdClass{
		source:         nil,
		err:            &FTSpellCheckCmdErrMethod{source: nil},
		val:            &FTSpellCheckCmdValMethod{source: nil},
		rawVal:         &FTSpellCheckCmdRawValMethod{source: nil},
		result:         &FTSpellCheckCmdResultMethod{source: nil},
		setErr:         &FTSpellCheckCmdSetErrMethod{source: nil},
		setFirstKeyPos: &FTSpellCheckCmdSetFirstKeyPosMethod{source: nil},
		string:         &FTSpellCheckCmdStringMethod{source: nil},
		fullName:       &FTSpellCheckCmdFullNameMethod{source: nil},
		rawResult:      &FTSpellCheckCmdRawResultMethod{source: nil},
		name:           &FTSpellCheckCmdNameMethod{source: nil},
		setVal:         &FTSpellCheckCmdSetValMethod{source: nil},
		args:           &FTSpellCheckCmdArgsMethod{source: nil},
	}
}

func NewFTSpellCheckCmdClassFrom(source *v9src.FTSpellCheckCmd) data.ClassStmt {
	return &FTSpellCheckCmdClass{
		source:         source,
		args:           &FTSpellCheckCmdArgsMethod{source: source},
		err:            &FTSpellCheckCmdErrMethod{source: source},
		setErr:         &FTSpellCheckCmdSetErrMethod{source: source},
		setFirstKeyPos: &FTSpellCheckCmdSetFirstKeyPosMethod{source: source},
		val:            &FTSpellCheckCmdValMethod{source: source},
		name:           &FTSpellCheckCmdNameMethod{source: source},
		rawResult:      &FTSpellCheckCmdRawResultMethod{source: source},
		fullName:       &FTSpellCheckCmdFullNameMethod{source: source},
		setVal:         &FTSpellCheckCmdSetValMethod{source: source},
		string:         &FTSpellCheckCmdStringMethod{source: source},
		rawVal:         &FTSpellCheckCmdRawValMethod{source: source},
		result:         &FTSpellCheckCmdResultMethod{source: source},
	}
}

type FTSpellCheckCmdClass struct {
	node.Node
	source         *v9src.FTSpellCheckCmd
	rawResult      data.Method
	setFirstKeyPos data.Method
	args           data.Method
	err            data.Method
	fullName       data.Method
	rawVal         data.Method
	string         data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	val            data.Method
	name           data.Method
}

func (s *FTSpellCheckCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTSpellCheckCmdClassFrom(&v9src.FTSpellCheckCmd{}), ctx.CreateBaseContext()), nil
}

func (s *FTSpellCheckCmdClass) GetName() string         { return "redis\\FTSpellCheckCmd" }
func (s *FTSpellCheckCmdClass) GetExtend() *string      { return nil }
func (s *FTSpellCheckCmdClass) GetImplements() []string { return nil }
func (s *FTSpellCheckCmdClass) AsString() string        { return "FTSpellCheckCmd{}" }
func (s *FTSpellCheckCmdClass) GetSource() any          { return s.source }
func (s *FTSpellCheckCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "err":
		return s.err, true
	case "fullName":
		return s.fullName, true
	case "rawResult":
		return s.rawResult, true
	case "rawVal":
		return s.rawVal, true
	case "setVal":
		return s.setVal, true
	case "setErr":
		return s.setErr, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *FTSpellCheckCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.setErr,
		s.setVal,
		s.string,
		s.val,
		s.err,
		s.fullName,
		s.rawResult,
		s.rawVal,
		s.result,
		s.setFirstKeyPos,
		s.name,
		s.args,
	}
}

func (s *FTSpellCheckCmdClass) GetConstruct() data.Method { return nil }

func (s *FTSpellCheckCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTSpellCheckCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *FTSpellCheckCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
