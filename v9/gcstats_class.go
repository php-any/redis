package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewGCStatsClass() data.ClassStmt {
	return &GCStatsClass{
		source: nil,
	}
}

func NewGCStatsClassFrom(source *v9src.GCStats) data.ClassStmt {
	return &GCStatsClass{
		source: source,
	}
}

type GCStatsClass struct {
	node.Node
	source *v9src.GCStats
}

func (s *GCStatsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewGCStatsClassFrom(&v9src.GCStats{}), ctx.CreateBaseContext()), nil
}

func (s *GCStatsClass) GetName() string         { return "redis\\GCStats" }
func (s *GCStatsClass) GetExtend() *string      { return nil }
func (s *GCStatsClass) GetImplements() []string { return nil }
func (s *GCStatsClass) AsString() string        { return "GCStats{}" }
func (s *GCStatsClass) GetSource() any          { return s.source }
func (s *GCStatsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *GCStatsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *GCStatsClass) GetConstruct() data.Method { return nil }

func (s *GCStatsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "BytesCollected":
		return node.NewProperty(nil, "BytesCollected", "public", true, data.NewAnyValue(s.source.BytesCollected)), true
	case "TotalMsRun":
		return node.NewProperty(nil, "TotalMsRun", "public", true, data.NewAnyValue(s.source.TotalMsRun)), true
	case "TotalCycles":
		return node.NewProperty(nil, "TotalCycles", "public", true, data.NewAnyValue(s.source.TotalCycles)), true
	case "AverageCycleTimeMs":
		return node.NewProperty(nil, "AverageCycleTimeMs", "public", true, data.NewAnyValue(s.source.AverageCycleTimeMs)), true
	case "LastRunTimeMs":
		return node.NewProperty(nil, "LastRunTimeMs", "public", true, data.NewAnyValue(s.source.LastRunTimeMs)), true
	case "GCNumericTreesMissed":
		return node.NewProperty(nil, "GCNumericTreesMissed", "public", true, data.NewAnyValue(s.source.GCNumericTreesMissed)), true
	case "GCBlocksDenied":
		return node.NewProperty(nil, "GCBlocksDenied", "public", true, data.NewAnyValue(s.source.GCBlocksDenied)), true
	}
	return nil, false
}

func (s *GCStatsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"BytesCollected":       node.NewProperty(nil, "BytesCollected", "public", true, data.NewAnyValue(nil)),
		"TotalMsRun":           node.NewProperty(nil, "TotalMsRun", "public", true, data.NewAnyValue(nil)),
		"TotalCycles":          node.NewProperty(nil, "TotalCycles", "public", true, data.NewAnyValue(nil)),
		"AverageCycleTimeMs":   node.NewProperty(nil, "AverageCycleTimeMs", "public", true, data.NewAnyValue(nil)),
		"LastRunTimeMs":        node.NewProperty(nil, "LastRunTimeMs", "public", true, data.NewAnyValue(nil)),
		"GCNumericTreesMissed": node.NewProperty(nil, "GCNumericTreesMissed", "public", true, data.NewAnyValue(nil)),
		"GCBlocksDenied":       node.NewProperty(nil, "GCBlocksDenied", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *GCStatsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "BytesCollected":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BytesCollected = val
		return nil
	case "TotalMsRun":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalMsRun = val
		return nil
	case "TotalCycles":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalCycles = val
		return nil
	case "AverageCycleTimeMs":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.AverageCycleTimeMs = val
		return nil
	case "LastRunTimeMs":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LastRunTimeMs = val
		return nil
	case "GCNumericTreesMissed":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GCNumericTreesMissed = val
		return nil
	case "GCBlocksDenied":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.GCBlocksDenied = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
