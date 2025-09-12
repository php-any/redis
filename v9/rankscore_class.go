package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewRankScoreClass() data.ClassStmt {
	return &RankScoreClass{
		source: nil,
	}
}

func NewRankScoreClassFrom(source *v9src.RankScore) data.ClassStmt {
	return &RankScoreClass{
		source: source,
	}
}

type RankScoreClass struct {
	node.Node
	source *v9src.RankScore
}

func (s *RankScoreClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewRankScoreClassFrom(&v9src.RankScore{}), ctx.CreateBaseContext()), nil
}

func (s *RankScoreClass) GetName() string         { return "redis\\RankScore" }
func (s *RankScoreClass) GetExtend() *string      { return nil }
func (s *RankScoreClass) GetImplements() []string { return nil }
func (s *RankScoreClass) AsString() string        { return "RankScore{}" }
func (s *RankScoreClass) GetSource() any          { return s.source }
func (s *RankScoreClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *RankScoreClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *RankScoreClass) GetConstruct() data.Method { return nil }

func (s *RankScoreClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Rank":
		return node.NewProperty(nil, "Rank", "public", true, data.NewAnyValue(s.source.Rank)), true
	case "Score":
		return node.NewProperty(nil, "Score", "public", true, data.NewAnyValue(s.source.Score)), true
	}
	return nil, false
}

func (s *RankScoreClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Rank":  node.NewProperty(nil, "Rank", "public", true, data.NewAnyValue(nil)),
		"Score": node.NewProperty(nil, "Score", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *RankScoreClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Rank":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Rank = val
		return nil
	case "Score":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Score = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
