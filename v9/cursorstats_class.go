package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCursorStatsClass() data.ClassStmt {
	return &CursorStatsClass{
		source: nil,
	}
}

func NewCursorStatsClassFrom(source *v9src.CursorStats) data.ClassStmt {
	return &CursorStatsClass{
		source: source,
	}
}

type CursorStatsClass struct {
	node.Node
	source *v9src.CursorStats
}

func (s *CursorStatsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCursorStatsClassFrom(&v9src.CursorStats{}), ctx.CreateBaseContext()), nil
}

func (s *CursorStatsClass) GetName() string         { return "redis\\CursorStats" }
func (s *CursorStatsClass) GetExtend() *string      { return nil }
func (s *CursorStatsClass) GetImplements() []string { return nil }
func (s *CursorStatsClass) AsString() string        { return "CursorStats{}" }
func (s *CursorStatsClass) GetSource() any          { return s.source }
func (s *CursorStatsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *CursorStatsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *CursorStatsClass) GetConstruct() data.Method { return nil }

func (s *CursorStatsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "GlobalIdle":
		return node.NewProperty(nil, "GlobalIdle", "public", true, data.NewAnyValue(s.source.GlobalIdle)), true
	case "GlobalTotal":
		return node.NewProperty(nil, "GlobalTotal", "public", true, data.NewAnyValue(s.source.GlobalTotal)), true
	case "IndexCapacity":
		return node.NewProperty(nil, "IndexCapacity", "public", true, data.NewAnyValue(s.source.IndexCapacity)), true
	case "IndexTotal":
		return node.NewProperty(nil, "IndexTotal", "public", true, data.NewAnyValue(s.source.IndexTotal)), true
	}
	return nil, false
}

func (s *CursorStatsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"GlobalIdle":    node.NewProperty(nil, "GlobalIdle", "public", true, data.NewAnyValue(nil)),
		"GlobalTotal":   node.NewProperty(nil, "GlobalTotal", "public", true, data.NewAnyValue(nil)),
		"IndexCapacity": node.NewProperty(nil, "IndexCapacity", "public", true, data.NewAnyValue(nil)),
		"IndexTotal":    node.NewProperty(nil, "IndexTotal", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *CursorStatsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "GlobalIdle":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GlobalIdle = val
		return nil
	case "GlobalTotal":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GlobalTotal = val
		return nil
	case "IndexCapacity":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexCapacity = val
		return nil
	case "IndexTotal":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexTotal = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
