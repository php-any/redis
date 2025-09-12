package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewFTCreateOptionsClass() data.ClassStmt {
	return &FTCreateOptionsClass{
		source: nil,
	}
}

func NewFTCreateOptionsClassFrom(source *v9src.FTCreateOptions) data.ClassStmt {
	return &FTCreateOptionsClass{
		source: source,
	}
}

type FTCreateOptionsClass struct {
	node.Node
	source *v9src.FTCreateOptions
}

func (s *FTCreateOptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewFTCreateOptionsClassFrom(&v9src.FTCreateOptions{}), ctx.CreateBaseContext()), nil
}

func (s *FTCreateOptionsClass) GetName() string         { return "redis\\FTCreateOptions" }
func (s *FTCreateOptionsClass) GetExtend() *string      { return nil }
func (s *FTCreateOptionsClass) GetImplements() []string { return nil }
func (s *FTCreateOptionsClass) AsString() string        { return "FTCreateOptions{}" }
func (s *FTCreateOptionsClass) GetSource() any          { return s.source }
func (s *FTCreateOptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *FTCreateOptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *FTCreateOptionsClass) GetConstruct() data.Method { return nil }

func (s *FTCreateOptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "OnHash":
		return node.NewProperty(nil, "OnHash", "public", true, data.NewAnyValue(s.source.OnHash)), true
	case "OnJSON":
		return node.NewProperty(nil, "OnJSON", "public", true, data.NewAnyValue(s.source.OnJSON)), true
	case "Prefix":
		return node.NewProperty(nil, "Prefix", "public", true, data.NewAnyValue(s.source.Prefix)), true
	case "Filter":
		return node.NewProperty(nil, "Filter", "public", true, data.NewAnyValue(s.source.Filter)), true
	case "DefaultLanguage":
		return node.NewProperty(nil, "DefaultLanguage", "public", true, data.NewAnyValue(s.source.DefaultLanguage)), true
	case "LanguageField":
		return node.NewProperty(nil, "LanguageField", "public", true, data.NewAnyValue(s.source.LanguageField)), true
	case "Score":
		return node.NewProperty(nil, "Score", "public", true, data.NewAnyValue(s.source.Score)), true
	case "ScoreField":
		return node.NewProperty(nil, "ScoreField", "public", true, data.NewAnyValue(s.source.ScoreField)), true
	case "PayloadField":
		return node.NewProperty(nil, "PayloadField", "public", true, data.NewAnyValue(s.source.PayloadField)), true
	case "MaxTextFields":
		return node.NewProperty(nil, "MaxTextFields", "public", true, data.NewAnyValue(s.source.MaxTextFields)), true
	case "NoOffsets":
		return node.NewProperty(nil, "NoOffsets", "public", true, data.NewAnyValue(s.source.NoOffsets)), true
	case "Temporary":
		return node.NewProperty(nil, "Temporary", "public", true, data.NewAnyValue(s.source.Temporary)), true
	case "NoHL":
		return node.NewProperty(nil, "NoHL", "public", true, data.NewAnyValue(s.source.NoHL)), true
	case "NoFields":
		return node.NewProperty(nil, "NoFields", "public", true, data.NewAnyValue(s.source.NoFields)), true
	case "NoFreqs":
		return node.NewProperty(nil, "NoFreqs", "public", true, data.NewAnyValue(s.source.NoFreqs)), true
	case "StopWords":
		return node.NewProperty(nil, "StopWords", "public", true, data.NewAnyValue(s.source.StopWords)), true
	case "SkipInitialScan":
		return node.NewProperty(nil, "SkipInitialScan", "public", true, data.NewAnyValue(s.source.SkipInitialScan)), true
	}
	return nil, false
}

func (s *FTCreateOptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"OnHash":          node.NewProperty(nil, "OnHash", "public", true, data.NewAnyValue(nil)),
		"OnJSON":          node.NewProperty(nil, "OnJSON", "public", true, data.NewAnyValue(nil)),
		"Prefix":          node.NewProperty(nil, "Prefix", "public", true, data.NewAnyValue(nil)),
		"Filter":          node.NewProperty(nil, "Filter", "public", true, data.NewAnyValue(nil)),
		"DefaultLanguage": node.NewProperty(nil, "DefaultLanguage", "public", true, data.NewAnyValue(nil)),
		"LanguageField":   node.NewProperty(nil, "LanguageField", "public", true, data.NewAnyValue(nil)),
		"Score":           node.NewProperty(nil, "Score", "public", true, data.NewAnyValue(nil)),
		"ScoreField":      node.NewProperty(nil, "ScoreField", "public", true, data.NewAnyValue(nil)),
		"PayloadField":    node.NewProperty(nil, "PayloadField", "public", true, data.NewAnyValue(nil)),
		"MaxTextFields":   node.NewProperty(nil, "MaxTextFields", "public", true, data.NewAnyValue(nil)),
		"NoOffsets":       node.NewProperty(nil, "NoOffsets", "public", true, data.NewAnyValue(nil)),
		"Temporary":       node.NewProperty(nil, "Temporary", "public", true, data.NewAnyValue(nil)),
		"NoHL":            node.NewProperty(nil, "NoHL", "public", true, data.NewAnyValue(nil)),
		"NoFields":        node.NewProperty(nil, "NoFields", "public", true, data.NewAnyValue(nil)),
		"NoFreqs":         node.NewProperty(nil, "NoFreqs", "public", true, data.NewAnyValue(nil)),
		"StopWords":       node.NewProperty(nil, "StopWords", "public", true, data.NewAnyValue(nil)),
		"SkipInitialScan": node.NewProperty(nil, "SkipInitialScan", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *FTCreateOptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "OnHash":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OnHash = val
		return nil
	case "OnJSON":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OnJSON = val
		return nil
	case "Prefix":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Prefix = val
		return nil
	case "Filter":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Filter = val
		return nil
	case "DefaultLanguage":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DefaultLanguage = val
		return nil
	case "LanguageField":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LanguageField = val
		return nil
	case "Score":
		val, err := utils.Convert[float64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Score = val
		return nil
	case "ScoreField":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ScoreField = val
		return nil
	case "PayloadField":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PayloadField = val
		return nil
	case "MaxTextFields":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxTextFields = val
		return nil
	case "NoOffsets":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoOffsets = val
		return nil
	case "Temporary":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Temporary = val
		return nil
	case "NoHL":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoHL = val
		return nil
	case "NoFields":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoFields = val
		return nil
	case "NoFreqs":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.NoFreqs = val
		return nil
	case "StopWords":
		val, err := utils.Convert[[]interface{}](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.StopWords = val
		return nil
	case "SkipInitialScan":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SkipInitialScan = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
