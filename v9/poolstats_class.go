package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewPoolStatsClass() data.ClassStmt {
	return &PoolStatsClass{
		source: nil,
	}
}

func NewPoolStatsClassFrom(source *v9src.PoolStats) data.ClassStmt {
	return &PoolStatsClass{
		source: source,
	}
}

type PoolStatsClass struct {
	node.Node
	source *v9src.PoolStats
}

func (s *PoolStatsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewPoolStatsClassFrom(&v9src.PoolStats{}), ctx.CreateBaseContext()), nil
}

func (s *PoolStatsClass) GetName() string         { return "redis\\PoolStats" }
func (s *PoolStatsClass) GetExtend() *string      { return nil }
func (s *PoolStatsClass) GetImplements() []string { return nil }
func (s *PoolStatsClass) AsString() string        { return "PoolStats{}" }
func (s *PoolStatsClass) GetSource() any          { return s.source }
func (s *PoolStatsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *PoolStatsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *PoolStatsClass) GetConstruct() data.Method { return nil }

func (s *PoolStatsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Hits":
		return node.NewProperty(nil, "Hits", "public", true, data.NewAnyValue(s.source.Hits)), true
	case "Misses":
		return node.NewProperty(nil, "Misses", "public", true, data.NewAnyValue(s.source.Misses)), true
	case "Timeouts":
		return node.NewProperty(nil, "Timeouts", "public", true, data.NewAnyValue(s.source.Timeouts)), true
	case "WaitCount":
		return node.NewProperty(nil, "WaitCount", "public", true, data.NewAnyValue(s.source.WaitCount)), true
	case "WaitDurationNs":
		return node.NewProperty(nil, "WaitDurationNs", "public", true, data.NewAnyValue(s.source.WaitDurationNs)), true
	case "TotalConns":
		return node.NewProperty(nil, "TotalConns", "public", true, data.NewAnyValue(s.source.TotalConns)), true
	case "IdleConns":
		return node.NewProperty(nil, "IdleConns", "public", true, data.NewAnyValue(s.source.IdleConns)), true
	case "StaleConns":
		return node.NewProperty(nil, "StaleConns", "public", true, data.NewAnyValue(s.source.StaleConns)), true
	}
	return nil, false
}

func (s *PoolStatsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Hits":           node.NewProperty(nil, "Hits", "public", true, data.NewAnyValue(nil)),
		"Misses":         node.NewProperty(nil, "Misses", "public", true, data.NewAnyValue(nil)),
		"Timeouts":       node.NewProperty(nil, "Timeouts", "public", true, data.NewAnyValue(nil)),
		"WaitCount":      node.NewProperty(nil, "WaitCount", "public", true, data.NewAnyValue(nil)),
		"WaitDurationNs": node.NewProperty(nil, "WaitDurationNs", "public", true, data.NewAnyValue(nil)),
		"TotalConns":     node.NewProperty(nil, "TotalConns", "public", true, data.NewAnyValue(nil)),
		"IdleConns":      node.NewProperty(nil, "IdleConns", "public", true, data.NewAnyValue(nil)),
		"StaleConns":     node.NewProperty(nil, "StaleConns", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *PoolStatsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Hits":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Hits = val
		return nil
	case "Misses":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Misses = val
		return nil
	case "Timeouts":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Timeouts = val
		return nil
	case "WaitCount":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WaitCount = val
		return nil
	case "WaitDurationNs":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WaitDurationNs = val
		return nil
	case "TotalConns":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalConns = val
		return nil
	case "IdleConns":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IdleConns = val
		return nil
	case "StaleConns":
		val, err := utils.Convert[uint32](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.StaleConns = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
