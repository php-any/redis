package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewClusterShardsCmdClass() data.ClassStmt {
	return &ClusterShardsCmdClass{
		source:         nil,
		string:         &ClusterShardsCmdStringMethod{source: nil},
		val:            &ClusterShardsCmdValMethod{source: nil},
		args:           &ClusterShardsCmdArgsMethod{source: nil},
		result:         &ClusterShardsCmdResultMethod{source: nil},
		setFirstKeyPos: &ClusterShardsCmdSetFirstKeyPosMethod{source: nil},
		err:            &ClusterShardsCmdErrMethod{source: nil},
		fullName:       &ClusterShardsCmdFullNameMethod{source: nil},
		name:           &ClusterShardsCmdNameMethod{source: nil},
		setErr:         &ClusterShardsCmdSetErrMethod{source: nil},
		setVal:         &ClusterShardsCmdSetValMethod{source: nil},
	}
}

func NewClusterShardsCmdClassFrom(source *v9src.ClusterShardsCmd) data.ClassStmt {
	return &ClusterShardsCmdClass{
		source:         source,
		result:         &ClusterShardsCmdResultMethod{source: source},
		setErr:         &ClusterShardsCmdSetErrMethod{source: source},
		setFirstKeyPos: &ClusterShardsCmdSetFirstKeyPosMethod{source: source},
		string:         &ClusterShardsCmdStringMethod{source: source},
		args:           &ClusterShardsCmdArgsMethod{source: source},
		val:            &ClusterShardsCmdValMethod{source: source},
		err:            &ClusterShardsCmdErrMethod{source: source},
		name:           &ClusterShardsCmdNameMethod{source: source},
		setVal:         &ClusterShardsCmdSetValMethod{source: source},
		fullName:       &ClusterShardsCmdFullNameMethod{source: source},
	}
}

type ClusterShardsCmdClass struct {
	node.Node
	source         *v9src.ClusterShardsCmd
	err            data.Method
	name           data.Method
	result         data.Method
	fullName       data.Method
	setErr         data.Method
	setVal         data.Method
	string         data.Method
	val            data.Method
	setFirstKeyPos data.Method
	args           data.Method
}

func (s *ClusterShardsCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewClusterShardsCmdClassFrom(&v9src.ClusterShardsCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ClusterShardsCmdClass) GetName() string         { return "redis\\ClusterShardsCmd" }
func (s *ClusterShardsCmdClass) GetExtend() *string      { return nil }
func (s *ClusterShardsCmdClass) GetImplements() []string { return nil }
func (s *ClusterShardsCmdClass) AsString() string        { return "ClusterShardsCmd{}" }
func (s *ClusterShardsCmdClass) GetSource() any          { return s.source }
func (s *ClusterShardsCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "args":
		return s.args, true
	case "name":
		return s.name, true
	case "result":
		return s.result, true
	case "string":
		return s.string, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "err":
		return s.err, true
	case "setErr":
		return s.setErr, true
	case "setVal":
		return s.setVal, true
	case "fullName":
		return s.fullName, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *ClusterShardsCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.val,
		s.result,
		s.setVal,
		s.name,
		s.setErr,
		s.args,
		s.err,
		s.fullName,
		s.setFirstKeyPos,
		s.string,
	}
}

func (s *ClusterShardsCmdClass) GetConstruct() data.Method { return nil }

func (s *ClusterShardsCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ClusterShardsCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ClusterShardsCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
