package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewIndexErrorsClass() data.ClassStmt {
	return &IndexErrorsClass{
		source: nil,
	}
}

func NewIndexErrorsClassFrom(source *v9src.IndexErrors) data.ClassStmt {
	return &IndexErrorsClass{
		source: source,
	}
}

type IndexErrorsClass struct {
	node.Node
	source *v9src.IndexErrors
}

func (s *IndexErrorsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewIndexErrorsClassFrom(&v9src.IndexErrors{}), ctx.CreateBaseContext()), nil
}

func (s *IndexErrorsClass) GetName() string         { return "redis\\IndexErrors" }
func (s *IndexErrorsClass) GetExtend() *string      { return nil }
func (s *IndexErrorsClass) GetImplements() []string { return nil }
func (s *IndexErrorsClass) AsString() string        { return "IndexErrors{}" }
func (s *IndexErrorsClass) GetSource() any          { return s.source }
func (s *IndexErrorsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *IndexErrorsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *IndexErrorsClass) GetConstruct() data.Method { return nil }

func (s *IndexErrorsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "IndexingFailures":
		return node.NewProperty(nil, "IndexingFailures", "public", true, data.NewAnyValue(s.source.IndexingFailures)), true
	case "LastIndexingError":
		return node.NewProperty(nil, "LastIndexingError", "public", true, data.NewAnyValue(s.source.LastIndexingError)), true
	case "LastIndexingErrorKey":
		return node.NewProperty(nil, "LastIndexingErrorKey", "public", true, data.NewAnyValue(s.source.LastIndexingErrorKey)), true
	}
	return nil, false
}

func (s *IndexErrorsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"IndexingFailures":     node.NewProperty(nil, "IndexingFailures", "public", true, data.NewAnyValue(nil)),
		"LastIndexingError":    node.NewProperty(nil, "LastIndexingError", "public", true, data.NewAnyValue(nil)),
		"LastIndexingErrorKey": node.NewProperty(nil, "LastIndexingErrorKey", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *IndexErrorsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "IndexingFailures":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IndexingFailures = val
		return nil
	case "LastIndexingError":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LastIndexingError = val
		return nil
	case "LastIndexingErrorKey":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LastIndexingErrorKey = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
