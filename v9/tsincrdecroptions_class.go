package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSIncrDecrOptionsClass() data.ClassStmt {
	return &TSIncrDecrOptionsClass{
		source: nil,
	}
}

func NewTSIncrDecrOptionsClassFrom(source *v9src.TSIncrDecrOptions) data.ClassStmt {
	return &TSIncrDecrOptionsClass{
		source: source,
	}
}

type TSIncrDecrOptionsClass struct {
	node.Node
	source *v9src.TSIncrDecrOptions
}

func (s *TSIncrDecrOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSIncrDecrOptionsClassFrom(&v9src.TSIncrDecrOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSIncrDecrOptionsClass) GetName() string         { return "redis\\TSIncrDecrOptions" }
func (s *TSIncrDecrOptionsClass) GetExtend() *string      { return nil }
func (s *TSIncrDecrOptionsClass) GetImplements() []string { return nil }
func (s *TSIncrDecrOptionsClass) AsString() string        { return "TSIncrDecrOptions{}" }
func (s *TSIncrDecrOptionsClass) GetSource() any          { return s.source }
func (s *TSIncrDecrOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSIncrDecrOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSIncrDecrOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSIncrDecrOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Timestamp":
		return node.NewProperty(nil, "Timestamp", "public", true, data.NewAnyValue(s.source.Timestamp)), true
	case "Retention":
		return node.NewProperty(nil, "Retention", "public", true, data.NewAnyValue(s.source.Retention)), true
	case "ChunkSize":
		return node.NewProperty(nil, "ChunkSize", "public", true, data.NewAnyValue(s.source.ChunkSize)), true
	case "Uncompressed":
		return node.NewProperty(nil, "Uncompressed", "public", true, data.NewAnyValue(s.source.Uncompressed)), true
	case "DuplicatePolicy":
		return node.NewProperty(nil, "DuplicatePolicy", "public", true, data.NewAnyValue(s.source.DuplicatePolicy)), true
	case "Labels":
		return node.NewProperty(nil, "Labels", "public", true, data.NewAnyValue(s.source.Labels)), true
	case "IgnoreMaxTimeDiff":
		return node.NewProperty(nil, "IgnoreMaxTimeDiff", "public", true, data.NewAnyValue(s.source.IgnoreMaxTimeDiff)), true
	case "IgnoreMaxValDiff":
		return node.NewProperty(nil, "IgnoreMaxValDiff", "public", true, data.NewAnyValue(s.source.IgnoreMaxValDiff)), true
	}
	return nil, false
}

func (s *TSIncrDecrOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Timestamp":         node.NewProperty(nil, "Timestamp", "public", true, data.NewAnyValue(nil)),
		"Retention":         node.NewProperty(nil, "Retention", "public", true, data.NewAnyValue(nil)),
		"ChunkSize":         node.NewProperty(nil, "ChunkSize", "public", true, data.NewAnyValue(nil)),
		"Uncompressed":      node.NewProperty(nil, "Uncompressed", "public", true, data.NewAnyValue(nil)),
		"DuplicatePolicy":   node.NewProperty(nil, "DuplicatePolicy", "public", true, data.NewAnyValue(nil)),
		"Labels":            node.NewProperty(nil, "Labels", "public", true, data.NewAnyValue(nil)),
		"IgnoreMaxTimeDiff": node.NewProperty(nil, "IgnoreMaxTimeDiff", "public", true, data.NewAnyValue(nil)),
		"IgnoreMaxValDiff":  node.NewProperty(nil, "IgnoreMaxValDiff", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSIncrDecrOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Timestamp":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Timestamp = val
		return nil
	case "Retention":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Retention = val
		return nil
	case "ChunkSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ChunkSize = val
		return nil
	case "Uncompressed":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Uncompressed = val
		return nil
	case "DuplicatePolicy":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DuplicatePolicy = val
		return nil
	case "Labels":
		val, err := utils.Convert[map[string]string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Labels = val
		return nil
	case "IgnoreMaxTimeDiff":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IgnoreMaxTimeDiff = val
		return nil
	case "IgnoreMaxValDiff":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IgnoreMaxValDiff = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
