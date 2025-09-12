package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewBFInfoCmdClass() data.ClassStmt {
	return &BFInfoCmdClass{
		source:         nil,
		args:           &BFInfoCmdArgsMethod{source: nil},
		name:           &BFInfoCmdNameMethod{source: nil},
		setVal:         &BFInfoCmdSetValMethod{source: nil},
		string:         &BFInfoCmdStringMethod{source: nil},
		err:            &BFInfoCmdErrMethod{source: nil},
		setErr:         &BFInfoCmdSetErrMethod{source: nil},
		fullName:       &BFInfoCmdFullNameMethod{source: nil},
		result:         &BFInfoCmdResultMethod{source: nil},
		setFirstKeyPos: &BFInfoCmdSetFirstKeyPosMethod{source: nil},
		val:            &BFInfoCmdValMethod{source: nil},
	}
}

func NewBFInfoCmdClassFrom(source *v9src.BFInfoCmd) data.ClassStmt {
	return &BFInfoCmdClass{
		source:         source,
		setFirstKeyPos: &BFInfoCmdSetFirstKeyPosMethod{source: source},
		string:         &BFInfoCmdStringMethod{source: source},
		val:            &BFInfoCmdValMethod{source: source},
		result:         &BFInfoCmdResultMethod{source: source},
		args:           &BFInfoCmdArgsMethod{source: source},
		err:            &BFInfoCmdErrMethod{source: source},
		fullName:       &BFInfoCmdFullNameMethod{source: source},
		setErr:         &BFInfoCmdSetErrMethod{source: source},
		setVal:         &BFInfoCmdSetValMethod{source: source},
		name:           &BFInfoCmdNameMethod{source: source},
	}
}

type BFInfoCmdClass struct {
	node.Node
	source         *v9src.BFInfoCmd
	name           data.Method
	result         data.Method
	setErr         data.Method
	setVal         data.Method
	fullName       data.Method
	args           data.Method
	setFirstKeyPos data.Method
	string         data.Method
	val            data.Method
	err            data.Method
}

func (s *BFInfoCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewBFInfoCmdClassFrom(&v9src.BFInfoCmd{}), ctx.CreateBaseContext()), nil
}

func (s *BFInfoCmdClass) GetName() string         { return "redis\\BFInfoCmd" }
func (s *BFInfoCmdClass) GetExtend() *string      { return nil }
func (s *BFInfoCmdClass) GetImplements() []string { return nil }
func (s *BFInfoCmdClass) AsString() string        { return "BFInfoCmd{}" }
func (s *BFInfoCmdClass) GetSource() any          { return s.source }
func (s *BFInfoCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "fullName":
		return s.fullName, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "name":
		return s.name, true
	case "val":
		return s.val, true
	case "result":
		return s.result, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	}
	return nil, false
}

func (s *BFInfoCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.name,
		s.result,
		s.setVal,
		s.args,
		s.setErr,
		s.val,
		s.fullName,
		s.setFirstKeyPos,
		s.string,
	}
}

func (s *BFInfoCmdClass) GetConstruct() data.Method { return nil }

func (s *BFInfoCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *BFInfoCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *BFInfoCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
