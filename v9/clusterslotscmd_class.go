package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewClusterSlotsCmdClass() data.ClassStmt {
	return &ClusterSlotsCmdClass{
		source:         nil,
		setVal:         &ClusterSlotsCmdSetValMethod{source: nil},
		string:         &ClusterSlotsCmdStringMethod{source: nil},
		args:           &ClusterSlotsCmdArgsMethod{source: nil},
		err:            &ClusterSlotsCmdErrMethod{source: nil},
		fullName:       &ClusterSlotsCmdFullNameMethod{source: nil},
		setErr:         &ClusterSlotsCmdSetErrMethod{source: nil},
		setFirstKeyPos: &ClusterSlotsCmdSetFirstKeyPosMethod{source: nil},
		result:         &ClusterSlotsCmdResultMethod{source: nil},
		val:            &ClusterSlotsCmdValMethod{source: nil},
		name:           &ClusterSlotsCmdNameMethod{source: nil},
	}
}

func NewClusterSlotsCmdClassFrom(source *v9src.ClusterSlotsCmd) data.ClassStmt {
	return &ClusterSlotsCmdClass{
		source:         source,
		args:           &ClusterSlotsCmdArgsMethod{source: source},
		err:            &ClusterSlotsCmdErrMethod{source: source},
		name:           &ClusterSlotsCmdNameMethod{source: source},
		result:         &ClusterSlotsCmdResultMethod{source: source},
		setErr:         &ClusterSlotsCmdSetErrMethod{source: source},
		setVal:         &ClusterSlotsCmdSetValMethod{source: source},
		fullName:       &ClusterSlotsCmdFullNameMethod{source: source},
		setFirstKeyPos: &ClusterSlotsCmdSetFirstKeyPosMethod{source: source},
		val:            &ClusterSlotsCmdValMethod{source: source},
		string:         &ClusterSlotsCmdStringMethod{source: source},
	}
}

type ClusterSlotsCmdClass struct {
	node.Node
	source         *v9src.ClusterSlotsCmd
	string         data.Method
	name           data.Method
	setFirstKeyPos data.Method
	val            data.Method
	args           data.Method
	fullName       data.Method
	setVal         data.Method
	err            data.Method
	result         data.Method
	setErr         data.Method
}

func (s *ClusterSlotsCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewClusterSlotsCmdClassFrom(&v9src.ClusterSlotsCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ClusterSlotsCmdClass) GetName() string         { return "redis\\ClusterSlotsCmd" }
func (s *ClusterSlotsCmdClass) GetExtend() *string      { return nil }
func (s *ClusterSlotsCmdClass) GetImplements() []string { return nil }
func (s *ClusterSlotsCmdClass) AsString() string        { return "ClusterSlotsCmd{}" }
func (s *ClusterSlotsCmdClass) GetSource() any          { return s.source }
func (s *ClusterSlotsCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
	case "name":
		return s.name, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	case "result":
		return s.result, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *ClusterSlotsCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.err,
		s.result,
		s.name,
		s.setVal,
		s.setErr,
		s.setFirstKeyPos,
		s.string,
		s.fullName,
		s.val,
	}
}

func (s *ClusterSlotsCmdClass) GetConstruct() data.Method { return nil }

func (s *ClusterSlotsCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ClusterSlotsCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ClusterSlotsCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
