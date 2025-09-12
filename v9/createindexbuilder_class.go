package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewCreateIndexBuilderClass() data.ClassStmt {
	return &CreateIndexBuilderClass{
		source:          nil,
		schema:          &CreateIndexBuilderSchemaMethod{source: nil},
		score:           &CreateIndexBuilderScoreMethod{source: nil},
		noOffsets:       &CreateIndexBuilderNoOffsetsMethod{source: nil},
		onHash:          &CreateIndexBuilderOnHashMethod{source: nil},
		scoreField:      &CreateIndexBuilderScoreFieldMethod{source: nil},
		defaultLanguage: &CreateIndexBuilderDefaultLanguageMethod{source: nil},
		noHL:            &CreateIndexBuilderNoHLMethod{source: nil},
		payloadField:    &CreateIndexBuilderPayloadFieldMethod{source: nil},
		onJSON:          &CreateIndexBuilderOnJSONMethod{source: nil},
		filter:          &CreateIndexBuilderFilterMethod{source: nil},
		skipInitialScan: &CreateIndexBuilderSkipInitialScanMethod{source: nil},
		noFields:        &CreateIndexBuilderNoFieldsMethod{source: nil},
		prefix:          &CreateIndexBuilderPrefixMethod{source: nil},
		run:             &CreateIndexBuilderRunMethod{source: nil},
		stopWords:       &CreateIndexBuilderStopWordsMethod{source: nil},
		temporary:       &CreateIndexBuilderTemporaryMethod{source: nil},
		languageField:   &CreateIndexBuilderLanguageFieldMethod{source: nil},
		noFreqs:         &CreateIndexBuilderNoFreqsMethod{source: nil},
	}
}

func NewCreateIndexBuilderClassFrom(source *v9src.CreateIndexBuilder) data.ClassStmt {
	return &CreateIndexBuilderClass{
		source:          source,
		onJSON:          &CreateIndexBuilderOnJSONMethod{source: source},
		run:             &CreateIndexBuilderRunMethod{source: source},
		scoreField:      &CreateIndexBuilderScoreFieldMethod{source: source},
		languageField:   &CreateIndexBuilderLanguageFieldMethod{source: source},
		noFreqs:         &CreateIndexBuilderNoFreqsMethod{source: source},
		schema:          &CreateIndexBuilderSchemaMethod{source: source},
		temporary:       &CreateIndexBuilderTemporaryMethod{source: source},
		filter:          &CreateIndexBuilderFilterMethod{source: source},
		noOffsets:       &CreateIndexBuilderNoOffsetsMethod{source: source},
		stopWords:       &CreateIndexBuilderStopWordsMethod{source: source},
		noHL:            &CreateIndexBuilderNoHLMethod{source: source},
		skipInitialScan: &CreateIndexBuilderSkipInitialScanMethod{source: source},
		payloadField:    &CreateIndexBuilderPayloadFieldMethod{source: source},
		prefix:          &CreateIndexBuilderPrefixMethod{source: source},
		defaultLanguage: &CreateIndexBuilderDefaultLanguageMethod{source: source},
		noFields:        &CreateIndexBuilderNoFieldsMethod{source: source},
		onHash:          &CreateIndexBuilderOnHashMethod{source: source},
		score:           &CreateIndexBuilderScoreMethod{source: source},
	}
}

type CreateIndexBuilderClass struct {
	node.Node
	source          *v9src.CreateIndexBuilder
	score           data.Method
	temporary       data.Method
	filter          data.Method
	noHL            data.Method
	onJSON          data.Method
	run             data.Method
	noOffsets       data.Method
	languageField   data.Method
	skipInitialScan data.Method
	noFields        data.Method
	onHash          data.Method
	scoreField      data.Method
	prefix          data.Method
	payloadField    data.Method
	schema          data.Method
	noFreqs         data.Method
	stopWords       data.Method
	defaultLanguage data.Method
}

func (s *CreateIndexBuilderClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewCreateIndexBuilderClassFrom(&v9src.CreateIndexBuilder{}), ctx.CreateBaseContext()), nil
}

func (s *CreateIndexBuilderClass) GetName() string         { return "redis\\CreateIndexBuilder" }
func (s *CreateIndexBuilderClass) GetExtend() *string      { return nil }
func (s *CreateIndexBuilderClass) GetImplements() []string { return nil }
func (s *CreateIndexBuilderClass) AsString() string        { return "CreateIndexBuilder{}" }
func (s *CreateIndexBuilderClass) GetSource() any          { return s.source }
func (s *CreateIndexBuilderClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "prefix":
		return s.prefix, true
	case "noFields":
		return s.noFields, true
	case "run":
		return s.run, true
	case "schema":
		return s.schema, true
	case "temporary":
		return s.temporary, true
	case "defaultLanguage":
		return s.defaultLanguage, true
	case "onHash":
		return s.onHash, true
	case "languageField":
		return s.languageField, true
	case "filter":
		return s.filter, true
	case "noHL":
		return s.noHL, true
	case "scoreField":
		return s.scoreField, true
	case "onJSON":
		return s.onJSON, true
	case "payloadField":
		return s.payloadField, true
	case "noFreqs":
		return s.noFreqs, true
	case "noOffsets":
		return s.noOffsets, true
	case "skipInitialScan":
		return s.skipInitialScan, true
	case "score":
		return s.score, true
	case "stopWords":
		return s.stopWords, true
	}
	return nil, false
}

func (s *CreateIndexBuilderClass) GetMethods() []data.Method {
	return []data.Method{
		s.payloadField,
		s.stopWords,
		s.noOffsets,
		s.prefix,
		s.score,
		s.onHash,
		s.languageField,
		s.run,
		s.temporary,
		s.noFreqs,
		s.noHL,
		s.skipInitialScan,
		s.scoreField,
		s.defaultLanguage,
		s.schema,
		s.filter,
		s.noFields,
		s.onJSON,
	}
}

func (s *CreateIndexBuilderClass) GetConstruct() data.Method { return nil }

func (s *CreateIndexBuilderClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *CreateIndexBuilderClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *CreateIndexBuilderClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
