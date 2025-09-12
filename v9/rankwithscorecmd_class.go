package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewRankWithScoreCmdClass() data.ClassStmt {
	return &RankWithScoreCmdClass{
		source:         nil,
		string:         &RankWithScoreCmdStringMethod{source: nil},
		result:         &RankWithScoreCmdResultMethod{source: nil},
		setErr:         &RankWithScoreCmdSetErrMethod{source: nil},
		setFirstKeyPos: &RankWithScoreCmdSetFirstKeyPosMethod{source: nil},
		err:            &RankWithScoreCmdErrMethod{source: nil},
		val:            &RankWithScoreCmdValMethod{source: nil},
		args:           &RankWithScoreCmdArgsMethod{source: nil},
		fullName:       &RankWithScoreCmdFullNameMethod{source: nil},
		name:           &RankWithScoreCmdNameMethod{source: nil},
		setVal:         &RankWithScoreCmdSetValMethod{source: nil},
	}
}

func NewRankWithScoreCmdClassFrom(source *v9src.RankWithScoreCmd) data.ClassStmt {
	return &RankWithScoreCmdClass{
		source:         source,
		setFirstKeyPos: &RankWithScoreCmdSetFirstKeyPosMethod{source: source},
		result:         &RankWithScoreCmdResultMethod{source: source},
		setErr:         &RankWithScoreCmdSetErrMethod{source: source},
		setVal:         &RankWithScoreCmdSetValMethod{source: source},
		val:            &RankWithScoreCmdValMethod{source: source},
		string:         &RankWithScoreCmdStringMethod{source: source},
		args:           &RankWithScoreCmdArgsMethod{source: source},
		err:            &RankWithScoreCmdErrMethod{source: source},
		name:           &RankWithScoreCmdNameMethod{source: source},
		fullName:       &RankWithScoreCmdFullNameMethod{source: source},
	}
}

type RankWithScoreCmdClass struct {
	node.Node
	source         *v9src.RankWithScoreCmd
	args           data.Method
	name           data.Method
	result         data.Method
	setVal         data.Method
	string         data.Method
	err            data.Method
	fullName       data.Method
	setErr         data.Method
	setFirstKeyPos data.Method
	val            data.Method
}

func (s *RankWithScoreCmdClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewRankWithScoreCmdClassFrom(&v9src.RankWithScoreCmd{}), ctx.CreateBaseContext()), nil
}

func (s *RankWithScoreCmdClass) GetName() string         { return "redis\\RankWithScoreCmd" }
func (s *RankWithScoreCmdClass) GetExtend() *string      { return nil }
func (s *RankWithScoreCmdClass) GetImplements() []string { return nil }
func (s *RankWithScoreCmdClass) AsString() string        { return "RankWithScoreCmd{}" }
func (s *RankWithScoreCmdClass) GetSource() any          { return s.source }
func (s *RankWithScoreCmdClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "name":
		return s.name, true
	case "setFirstKeyPos":
		return s.setFirstKeyPos, true
	case "string":
		return s.string, true
	case "val":
		return s.val, true
	case "setErr":
		return s.setErr, true
	case "fullName":
		return s.fullName, true
	case "result":
		return s.result, true
	case "setVal":
		return s.setVal, true
	case "args":
		return s.args, true
	case "err":
		return s.err, true
	}
	return nil, false
}

func (s *RankWithScoreCmdClass) GetMethods() []data.Method {
	return []data.Method{
		s.args,
		s.fullName,
		s.setFirstKeyPos,
		s.setVal,
		s.string,
		s.err,
		s.val,
		s.setErr,
		s.name,
		s.result,
	}
}

func (s *RankWithScoreCmdClass) GetConstruct() data.Method { return nil }

func (s *RankWithScoreCmdClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *RankWithScoreCmdClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *RankWithScoreCmdClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
