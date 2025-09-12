package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTDigestInfoClass() data.ClassStmt {
	return &TDigestInfoClass{
		source: nil,
	}
}

func NewTDigestInfoClassFrom(source *v9src.TDigestInfo) data.ClassStmt {
	return &TDigestInfoClass{
		source: source,
	}
}

type TDigestInfoClass struct {
	node.Node
	source *v9src.TDigestInfo
}

func (s *TDigestInfoClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTDigestInfoClassFrom(&v9src.TDigestInfo{}), ctx.CreateBaseContext()), nil
}

func (s *TDigestInfoClass) GetName() string         { return "redis\\TDigestInfo" }
func (s *TDigestInfoClass) GetExtend() *string      { return nil }
func (s *TDigestInfoClass) GetImplements() []string { return nil }
func (s *TDigestInfoClass) AsString() string        { return "TDigestInfo{}" }
func (s *TDigestInfoClass) GetSource() any          { return s.source }
func (s *TDigestInfoClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TDigestInfoClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TDigestInfoClass) GetConstruct() data.Method { return nil }

func (s *TDigestInfoClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Compression":
		return node.NewProperty(nil, "Compression", "public", true, data.NewAnyValue(s.source.Compression)), true
	case "Capacity":
		return node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(s.source.Capacity)), true
	case "MergedNodes":
		return node.NewProperty(nil, "MergedNodes", "public", true, data.NewAnyValue(s.source.MergedNodes)), true
	case "UnmergedNodes":
		return node.NewProperty(nil, "UnmergedNodes", "public", true, data.NewAnyValue(s.source.UnmergedNodes)), true
	case "MergedWeight":
		return node.NewProperty(nil, "MergedWeight", "public", true, data.NewAnyValue(s.source.MergedWeight)), true
	case "UnmergedWeight":
		return node.NewProperty(nil, "UnmergedWeight", "public", true, data.NewAnyValue(s.source.UnmergedWeight)), true
	case "Observations":
		return node.NewProperty(nil, "Observations", "public", true, data.NewAnyValue(s.source.Observations)), true
	case "TotalCompressions":
		return node.NewProperty(nil, "TotalCompressions", "public", true, data.NewAnyValue(s.source.TotalCompressions)), true
	case "MemoryUsage":
		return node.NewProperty(nil, "MemoryUsage", "public", true, data.NewAnyValue(s.source.MemoryUsage)), true
	}
	return nil, false
}

func (s *TDigestInfoClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Compression":       node.NewProperty(nil, "Compression", "public", true, data.NewAnyValue(nil)),
		"Capacity":          node.NewProperty(nil, "Capacity", "public", true, data.NewAnyValue(nil)),
		"MergedNodes":       node.NewProperty(nil, "MergedNodes", "public", true, data.NewAnyValue(nil)),
		"UnmergedNodes":     node.NewProperty(nil, "UnmergedNodes", "public", true, data.NewAnyValue(nil)),
		"MergedWeight":      node.NewProperty(nil, "MergedWeight", "public", true, data.NewAnyValue(nil)),
		"UnmergedWeight":    node.NewProperty(nil, "UnmergedWeight", "public", true, data.NewAnyValue(nil)),
		"Observations":      node.NewProperty(nil, "Observations", "public", true, data.NewAnyValue(nil)),
		"TotalCompressions": node.NewProperty(nil, "TotalCompressions", "public", true, data.NewAnyValue(nil)),
		"MemoryUsage":       node.NewProperty(nil, "MemoryUsage", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TDigestInfoClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Compression":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Compression = val
		return nil
	case "Capacity":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Capacity = val
		return nil
	case "MergedNodes":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MergedNodes = val
		return nil
	case "UnmergedNodes":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.UnmergedNodes = val
		return nil
	case "MergedWeight":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MergedWeight = val
		return nil
	case "UnmergedWeight":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.UnmergedWeight = val
		return nil
	case "Observations":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Observations = val
		return nil
	case "TotalCompressions":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalCompressions = val
		return nil
	case "MemoryUsage":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MemoryUsage = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
