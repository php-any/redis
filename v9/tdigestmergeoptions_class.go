package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTDigestMergeOptionsClass() data.ClassStmt {
	return &TDigestMergeOptionsClass{
		source: nil,
	}
}

func NewTDigestMergeOptionsClassFrom(source *v9src.TDigestMergeOptions) data.ClassStmt {
	return &TDigestMergeOptionsClass{
		source: source,
	}
}

type TDigestMergeOptionsClass struct {
	node.Node
	source *v9src.TDigestMergeOptions
}

func (s *TDigestMergeOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTDigestMergeOptionsClassFrom(&v9src.TDigestMergeOptions{}), ctx.CreateBaseContext()), nil
}

func (s *TDigestMergeOptionsClass) GetName() string         { return "redis\\TDigestMergeOptions" }
func (s *TDigestMergeOptionsClass) GetExtend() *string      { return nil }
func (s *TDigestMergeOptionsClass) GetImplements() []string { return nil }
func (s *TDigestMergeOptionsClass) AsString() string        { return "TDigestMergeOptions{}" }
func (s *TDigestMergeOptionsClass) GetSource() any          { return s.source }
func (s *TDigestMergeOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TDigestMergeOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TDigestMergeOptionsClass) GetConstruct() data.Method { return nil }

func (s *TDigestMergeOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Compression":
		return node.NewProperty(nil, "Compression", "public", true, data.NewAnyValue(s.source.Compression)), true
	case "Override":
		return node.NewProperty(nil, "Override", "public", true, data.NewAnyValue(s.source.Override)), true
	}
	return nil, false
}

func (s *TDigestMergeOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Compression": node.NewProperty(nil, "Compression", "public", true, data.NewAnyValue(nil)),
		"Override":    node.NewProperty(nil, "Override", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TDigestMergeOptionsClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Override":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Override = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
