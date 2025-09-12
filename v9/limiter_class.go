package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewLimiterClass() data.ClassStmt {
	return &LimiterClass{
		source:       nil,
		allow:        &LimiterAllowMethod{source: nil},
		reportResult: &LimiterReportResultMethod{source: nil},
	}
}

func NewLimiterClassFrom(source v9src.Limiter) data.ClassStmt {
	return &LimiterClass{
		source:       source,
		reportResult: &LimiterReportResultMethod{source: source},
		allow:        &LimiterAllowMethod{source: source},
	}
}

type LimiterClass struct {
	node.Node
	source       v9src.Limiter
	allow        data.Method
	reportResult data.Method
}

func (s *LimiterClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewLimiterClassFrom(nil), ctx.CreateBaseContext()), nil
}

func (s *LimiterClass) GetName() string         { return "redis\\Limiter" }
func (s *LimiterClass) GetExtend() *string      { return nil }
func (s *LimiterClass) GetImplements() []string { return nil }
func (s *LimiterClass) AsString() string        { return "Limiter{}" }
func (s *LimiterClass) GetSource() any          { return s.source }
func (s *LimiterClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "allow":
		return s.allow, true
	case "reportResult":
		return s.reportResult, true
	}
	return nil, false
}

func (s *LimiterClass) GetMethods() []data.Method {
	return []data.Method{
		s.allow,
		s.reportResult,
	}
}

func (s *LimiterClass) GetConstruct() data.Method { return nil }

func (s *LimiterClass) GetProperty(name string) (data.Property, bool) {
	return nil, false
}

func (s *LimiterClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}
