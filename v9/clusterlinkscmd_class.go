package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewClusterLinksCmdClass() data.ClassStmt {
	return &ClusterLinksCmdClass{
		source:         nil,
		fullName:       &ClusterLinksCmdFullNameMethod{source: nil},
		name:           &ClusterLinksCmdNameMethod{source: nil},
		result:         &ClusterLinksCmdResultMethod{source: nil},
		setVal:         &ClusterLinksCmdSetValMethod{source: nil},
		string:         &ClusterLinksCmdStringMethod{source: nil},
		val:            &ClusterLinksCmdValMethod{source: nil},
		err:            &ClusterLinksCmdErrMethod{source: nil},
		setErr:         &ClusterLinksCmdSetErrMethod{source: nil},
		setFirstKeyPos: &ClusterLinksCmdSetFirstKeyPosMethod{source: nil},
		args:           &ClusterLinksCmdArgsMethod{source: nil},
	}
}

func NewClusterLinksCmdClassFrom(source *v9src.ClusterLinksCmd) data.ClassStmt {
	return &ClusterLinksCmdClass{
		source:         source,
		val:            &ClusterLinksCmdValMethod{source: source},
		name:           &ClusterLinksCmdNameMethod{source: source},
		setErr:         &ClusterLinksCmdSetErrMethod{source: source},
		err:            &ClusterLinksCmdErrMethod{source: source},
		setFirstKeyPos: &ClusterLinksCmdSetFirstKeyPosMethod{source: source},
		args:           &ClusterLinksCmdArgsMethod{source: source},
		fullName:       &ClusterLinksCmdFullNameMethod{source: source},
		result:         &ClusterLinksCmdResultMethod{source: source},
		setVal:         &ClusterLinksCmdSetValMethod{source: source},
		string:         &ClusterLinksCmdStringMethod{source: source},
	}
}

type ClusterLinksCmdClass struct {
	node.Node
	source         *v9src.ClusterLinksCmd
	result         data.Method
	name           data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	fullName       data.Method
	val            data.Method
	args           data.Method
	err            data.Method
	setVal         data.Method
	string         data.Method
}

func (s *ClusterLinksCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewClusterLinksCmdClassFrom(&v9src.ClusterLinksCmd{}), ctx.CreateBaseContext()), nil
}

func (s *ClusterLinksCmdClass) GetName() string         { return "redis\\ClusterLinksCmd" }
func (s *ClusterLinksCmdClass) GetExtend() *string      { return nil }
func (s *ClusterLinksCmdClass) GetImplements() []string { return nil }
func (s *ClusterLinksCmdClass) AsString() string        { return "ClusterLinksCmd{}" }
func (s *ClusterLinksCmdClass) GetSource() any          { return s.source }
func (s *ClusterLinksCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "val":
		return s.val, true
	case "fullName":
		return s.fullName, true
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
	case "err":
		return s.err, true
	case "name":
		return s.name, true
	case "setVal":
		return s.setVal, true
	}
	return nil, false
}

func (s *ClusterLinksCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.setErr,
		s.val,
		s.result,
		s.string,
		s.name,
		s.setFirstKeyPos,
		s.args,
		s.fullName,
		s.setVal,
	}
}

func (s *ClusterLinksCmdClass) GetConstruct() data.Method { return nil }

func (s *ClusterLinksCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ClusterLinksCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ClusterLinksCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
