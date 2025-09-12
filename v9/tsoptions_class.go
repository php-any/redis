package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSOptionsClass() data.ClassStmt {
	return &TSOptionsClass{
		source: nil,
	}
}

func NewTSOptionsClassFrom(source *v9src.TSOptions) data.ClassStmt {
	return &TSOptionsClass{
		source: source,
	}
}

type TSOptionsClass struct {
	node.Node
	source *v9src.TSOptions
}

func (s *TSOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSOptionsClassFrom(&v9src.TSOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TSOptionsClass) GetName() string         { return "redis\\TSOptions" }
func (s *TSOptionsClass) GetExtend() *string      { return nil }
func (s *TSOptionsClass) GetImplements() []string { return nil }
func (s *TSOptionsClass) AsString() string        { return "TSOptions{}" }
func (s *TSOptionsClass) GetSource() any          { return s.source }
func (s *TSOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSOptionsClass) GetConstruct() data.Method { return nil }

func (s *TSOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Retention":
		return node.NewProperty(nil, "Retention", "public", true, data.NewAnyValue(s.source.Retention)), true
	case "ChunkSize":
		return node.NewProperty(nil, "ChunkSize", "public", true, data.NewAnyValue(s.source.ChunkSize)), true
	case "Encoding":
		return node.NewProperty(nil, "Encoding", "public", true, data.NewAnyValue(s.source.Encoding)), true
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

func (s *TSOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Retention":         node.NewProperty(nil, "Retention", "public", true, data.NewAnyValue(nil)),
		"ChunkSize":         node.NewProperty(nil, "ChunkSize", "public", true, data.NewAnyValue(nil)),
		"Encoding":          node.NewProperty(nil, "Encoding", "public", true, data.NewAnyValue(nil)),
		"DuplicatePolicy":   node.NewProperty(nil, "DuplicatePolicy", "public", true, data.NewAnyValue(nil)),
		"Labels":            node.NewProperty(nil, "Labels", "public", true, data.NewAnyValue(nil)),
		"IgnoreMaxTimeDiff": node.NewProperty(nil, "IgnoreMaxTimeDiff", "public", true, data.NewAnyValue(nil)),
		"IgnoreMaxValDiff":  node.NewProperty(nil, "IgnoreMaxValDiff", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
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
	case "Encoding":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Encoding = val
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
