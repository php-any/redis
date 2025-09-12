package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewScanIteratorClass() data.ClassStmt {
	return &ScanIteratorClass{
		source: nil,
		val:    &ScanIteratorValMethod{source: nil},
		err:    &ScanIteratorErrMethod{source: nil},
		next:   &ScanIteratorNextMethod{source: nil},
	}
}

func NewScanIteratorClassFrom(source *v9src.ScanIterator) data.ClassStmt {
	return &ScanIteratorClass{
		source: source,
		err:    &ScanIteratorErrMethod{source: source},
		next:   &ScanIteratorNextMethod{source: source},
		val:    &ScanIteratorValMethod{source: source},
	}
}

type ScanIteratorClass struct {
	node.Node
	source *v9src.ScanIterator
	err    data.Method
	next   data.Method
	val    data.Method
}

func (s *ScanIteratorClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewScanIteratorClassFrom(&v9src.ScanIterator{}), ctx.CreateBaseContext()), nil
}

func (s *ScanIteratorClass) GetName() string         { return "redis\\ScanIterator" }
func (s *ScanIteratorClass) GetExtend() *string      { return nil }
func (s *ScanIteratorClass) GetImplements() []string { return nil }
func (s *ScanIteratorClass) AsString() string        { return "ScanIterator{}" }
func (s *ScanIteratorClass) GetSource() any          { return s.source }
func (s *ScanIteratorClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "err":
		return s.err, true
	case "next":
		return s.next, true
	case "val":
		return s.val, true
	}
	return nil, false
}

func (s *ScanIteratorClass) GetMethods() []data.Method {
	return []data.Method{
		s.err,
		s.next,
		s.val,
	}
}

func (s *ScanIteratorClass) GetConstruct() data.Method { return nil }

func (s *ScanIteratorClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ScanIteratorClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ScanIteratorClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
