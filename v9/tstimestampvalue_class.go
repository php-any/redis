package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewTSTimestampValueClass() data.ClassStmt {
	return &TSTimestampValueClass{
		source: nil,
	}
}

func NewTSTimestampValueClassFrom(source *v9src.TSTimestampValue) data.ClassStmt {
	return &TSTimestampValueClass{
		source: source,
	}
}

type TSTimestampValueClass struct {
	node.Node
	source *v9src.TSTimestampValue
}

func (s *TSTimestampValueClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewTSTimestampValueClassFrom(&v9src.TSTimestampValue{}), ctx.CreateBaseContext()), nil
}

func (s *TSTimestampValueClass) GetName() string         { return "redis\\TSTimestampValue" }
func (s *TSTimestampValueClass) GetExtend() *string      { return nil }
func (s *TSTimestampValueClass) GetImplements() []string { return nil }
func (s *TSTimestampValueClass) AsString() string        { return "TSTimestampValue{}" }
func (s *TSTimestampValueClass) GetSource() any          { return s.source }
func (s *TSTimestampValueClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *TSTimestampValueClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *TSTimestampValueClass) GetConstruct() data.Method { return nil }

func (s *TSTimestampValueClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Timestamp":
		return node.NewProperty(nil, "Timestamp", "public", true, data.NewAnyValue(s.source.Timestamp)), true
	case "Value":
		return node.NewProperty(nil, "Value", "public", true, data.NewAnyValue(s.source.Value)), true
	}
	return nil, false
}

func (s *TSTimestampValueClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Timestamp": node.NewProperty(nil, "Timestamp", "public", true, data.NewAnyValue(nil)),
		"Value":     node.NewProperty(nil, "Value", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *TSTimestampValueClass) SetProperty(name string, value data.Value) data.Control {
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
	case "Value":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Value = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
