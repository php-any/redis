package v9

import (
	"context"
	"crypto/tls"
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/auth"
	"net"
	"time"
)

func NewOptionsClass() data.ClassStmt {
	return &OptionsClass{
		source: nil,
	}
}

func NewOptionsClassFrom(source *v9src.Options) data.ClassStmt {
	return &OptionsClass{
		source: source,
	}
}

type OptionsClass struct {
	node.Node
	source *v9src.Options
}

func (s *OptionsClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewOptionsClassFrom(&v9src.Options{}), ctx.CreateBaseContext()), nil
}

func (s *OptionsClass) GetName() string         { return "redis\\Options" }
func (s *OptionsClass) GetExtend() *string      { return nil }
func (s *OptionsClass) GetImplements() []string { return nil }
func (s *OptionsClass) AsString() string        { return "Options{}" }
func (s *OptionsClass) GetSource() any          { return s.source }
func (s *OptionsClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *OptionsClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *OptionsClass) GetConstruct() data.Method { return nil }

func (s *OptionsClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "Network":
		return node.NewProperty(nil, "Network", "public", true, data.NewAnyValue(s.source.Network)), true
	case "Addr":
		return node.NewProperty(nil, "Addr", "public", true, data.NewAnyValue(s.source.Addr)), true
	case "ClientName":
		return node.NewProperty(nil, "ClientName", "public", true, data.NewAnyValue(s.source.ClientName)), true
	case "Dialer":
		return node.NewProperty(nil, "Dialer", "public", true, data.NewAnyValue(s.source.Dialer)), true
	case "OnConnect":
		return node.NewProperty(nil, "OnConnect", "public", true, data.NewAnyValue(s.source.OnConnect)), true
	case "Protocol":
		return node.NewProperty(nil, "Protocol", "public", true, data.NewAnyValue(s.source.Protocol)), true
	case "Username":
		return node.NewProperty(nil, "Username", "public", true, data.NewAnyValue(s.source.Username)), true
	case "Password":
		return node.NewProperty(nil, "Password", "public", true, data.NewAnyValue(s.source.Password)), true
	case "CredentialsProvider":
		return node.NewProperty(nil, "CredentialsProvider", "public", true, data.NewAnyValue(s.source.CredentialsProvider)), true
	case "CredentialsProviderContext":
		return node.NewProperty(nil, "CredentialsProviderContext", "public", true, data.NewAnyValue(s.source.CredentialsProviderContext)), true
	case "StreamingCredentialsProvider":
		return node.NewProperty(nil, "StreamingCredentialsProvider", "public", true, data.NewAnyValue(s.source.StreamingCredentialsProvider)), true
	case "DB":
		return node.NewProperty(nil, "DB", "public", true, data.NewAnyValue(s.source.DB)), true
	case "MaxRetries":
		return node.NewProperty(nil, "MaxRetries", "public", true, data.NewAnyValue(s.source.MaxRetries)), true
	case "MinRetryBackoff":
		return node.NewProperty(nil, "MinRetryBackoff", "public", true, data.NewAnyValue(s.source.MinRetryBackoff)), true
	case "MaxRetryBackoff":
		return node.NewProperty(nil, "MaxRetryBackoff", "public", true, data.NewAnyValue(s.source.MaxRetryBackoff)), true
	case "DialTimeout":
		return node.NewProperty(nil, "DialTimeout", "public", true, data.NewAnyValue(s.source.DialTimeout)), true
	case "ReadTimeout":
		return node.NewProperty(nil, "ReadTimeout", "public", true, data.NewAnyValue(s.source.ReadTimeout)), true
	case "WriteTimeout":
		return node.NewProperty(nil, "WriteTimeout", "public", true, data.NewAnyValue(s.source.WriteTimeout)), true
	case "ContextTimeoutEnabled":
		return node.NewProperty(nil, "ContextTimeoutEnabled", "public", true, data.NewAnyValue(s.source.ContextTimeoutEnabled)), true
	case "ReadBufferSize":
		return node.NewProperty(nil, "ReadBufferSize", "public", true, data.NewAnyValue(s.source.ReadBufferSize)), true
	case "WriteBufferSize":
		return node.NewProperty(nil, "WriteBufferSize", "public", true, data.NewAnyValue(s.source.WriteBufferSize)), true
	case "PoolFIFO":
		return node.NewProperty(nil, "PoolFIFO", "public", true, data.NewAnyValue(s.source.PoolFIFO)), true
	case "PoolSize":
		return node.NewProperty(nil, "PoolSize", "public", true, data.NewAnyValue(s.source.PoolSize)), true
	case "PoolTimeout":
		return node.NewProperty(nil, "PoolTimeout", "public", true, data.NewAnyValue(s.source.PoolTimeout)), true
	case "MinIdleConns":
		return node.NewProperty(nil, "MinIdleConns", "public", true, data.NewAnyValue(s.source.MinIdleConns)), true
	case "MaxIdleConns":
		return node.NewProperty(nil, "MaxIdleConns", "public", true, data.NewAnyValue(s.source.MaxIdleConns)), true
	case "MaxActiveConns":
		return node.NewProperty(nil, "MaxActiveConns", "public", true, data.NewAnyValue(s.source.MaxActiveConns)), true
	case "ConnMaxIdleTime":
		return node.NewProperty(nil, "ConnMaxIdleTime", "public", true, data.NewAnyValue(s.source.ConnMaxIdleTime)), true
	case "ConnMaxLifetime":
		return node.NewProperty(nil, "ConnMaxLifetime", "public", true, data.NewAnyValue(s.source.ConnMaxLifetime)), true
	case "TLSConfig":
		return node.NewProperty(nil, "TLSConfig", "public", true, data.NewAnyValue(s.source.TLSConfig)), true
	case "Limiter":
		return node.NewProperty(nil, "Limiter", "public", true, data.NewAnyValue(s.source.Limiter)), true
	case "DisableIndentity":
		return node.NewProperty(nil, "DisableIndentity", "public", true, data.NewAnyValue(s.source.DisableIndentity)), true
	case "DisableIdentity":
		return node.NewProperty(nil, "DisableIdentity", "public", true, data.NewAnyValue(s.source.DisableIdentity)), true
	case "IdentitySuffix":
		return node.NewProperty(nil, "IdentitySuffix", "public", true, data.NewAnyValue(s.source.IdentitySuffix)), true
	case "UnstableResp3":
		return node.NewProperty(nil, "UnstableResp3", "public", true, data.NewAnyValue(s.source.UnstableResp3)), true
	}
	return nil, false
}

func (s *OptionsClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"Network":                      node.NewProperty(nil, "Network", "public", true, data.NewAnyValue(nil)),
		"Addr":                         node.NewProperty(nil, "Addr", "public", true, data.NewAnyValue(nil)),
		"ClientName":                   node.NewProperty(nil, "ClientName", "public", true, data.NewAnyValue(nil)),
		"Dialer":                       node.NewProperty(nil, "Dialer", "public", true, data.NewAnyValue(nil)),
		"OnConnect":                    node.NewProperty(nil, "OnConnect", "public", true, data.NewAnyValue(nil)),
		"Protocol":                     node.NewProperty(nil, "Protocol", "public", true, data.NewAnyValue(nil)),
		"Username":                     node.NewProperty(nil, "Username", "public", true, data.NewAnyValue(nil)),
		"Password":                     node.NewProperty(nil, "Password", "public", true, data.NewAnyValue(nil)),
		"CredentialsProvider":          node.NewProperty(nil, "CredentialsProvider", "public", true, data.NewAnyValue(nil)),
		"CredentialsProviderContext":   node.NewProperty(nil, "CredentialsProviderContext", "public", true, data.NewAnyValue(nil)),
		"StreamingCredentialsProvider": node.NewProperty(nil, "StreamingCredentialsProvider", "public", true, data.NewAnyValue(nil)),
		"DB":                           node.NewProperty(nil, "DB", "public", true, data.NewAnyValue(nil)),
		"MaxRetries":                   node.NewProperty(nil, "MaxRetries", "public", true, data.NewAnyValue(nil)),
		"MinRetryBackoff":              node.NewProperty(nil, "MinRetryBackoff", "public", true, data.NewAnyValue(nil)),
		"MaxRetryBackoff":              node.NewProperty(nil, "MaxRetryBackoff", "public", true, data.NewAnyValue(nil)),
		"DialTimeout":                  node.NewProperty(nil, "DialTimeout", "public", true, data.NewAnyValue(nil)),
		"ReadTimeout":                  node.NewProperty(nil, "ReadTimeout", "public", true, data.NewAnyValue(nil)),
		"WriteTimeout":                 node.NewProperty(nil, "WriteTimeout", "public", true, data.NewAnyValue(nil)),
		"ContextTimeoutEnabled":        node.NewProperty(nil, "ContextTimeoutEnabled", "public", true, data.NewAnyValue(nil)),
		"ReadBufferSize":               node.NewProperty(nil, "ReadBufferSize", "public", true, data.NewAnyValue(nil)),
		"WriteBufferSize":              node.NewProperty(nil, "WriteBufferSize", "public", true, data.NewAnyValue(nil)),
		"PoolFIFO":                     node.NewProperty(nil, "PoolFIFO", "public", true, data.NewAnyValue(nil)),
		"PoolSize":                     node.NewProperty(nil, "PoolSize", "public", true, data.NewAnyValue(nil)),
		"PoolTimeout":                  node.NewProperty(nil, "PoolTimeout", "public", true, data.NewAnyValue(nil)),
		"MinIdleConns":                 node.NewProperty(nil, "MinIdleConns", "public", true, data.NewAnyValue(nil)),
		"MaxIdleConns":                 node.NewProperty(nil, "MaxIdleConns", "public", true, data.NewAnyValue(nil)),
		"MaxActiveConns":               node.NewProperty(nil, "MaxActiveConns", "public", true, data.NewAnyValue(nil)),
		"ConnMaxIdleTime":              node.NewProperty(nil, "ConnMaxIdleTime", "public", true, data.NewAnyValue(nil)),
		"ConnMaxLifetime":              node.NewProperty(nil, "ConnMaxLifetime", "public", true, data.NewAnyValue(nil)),
		"TLSConfig":                    node.NewProperty(nil, "TLSConfig", "public", true, data.NewAnyValue(nil)),
		"Limiter":                      node.NewProperty(nil, "Limiter", "public", true, data.NewAnyValue(nil)),
		"DisableIndentity":             node.NewProperty(nil, "DisableIndentity", "public", true, data.NewAnyValue(nil)),
		"DisableIdentity":              node.NewProperty(nil, "DisableIdentity", "public", true, data.NewAnyValue(nil)),
		"IdentitySuffix":               node.NewProperty(nil, "IdentitySuffix", "public", true, data.NewAnyValue(nil)),
		"UnstableResp3":                node.NewProperty(nil, "UnstableResp3", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *OptionsClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "Network":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Network = val
		return nil
	case "Addr":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Addr = val
		return nil
	case "ClientName":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ClientName = val
		return nil
	case "Dialer":
		val, err := utils.Convert[func(context.Context, string, string) (net.Conn, error)](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Dialer = val
		return nil
	case "OnConnect":
		val, err := utils.Convert[func(context.Context, *v9src.Conn) error](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OnConnect = val
		return nil
	case "Protocol":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Protocol = val
		return nil
	case "Username":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Username = val
		return nil
	case "Password":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Password = val
		return nil
	case "CredentialsProvider":
		val, err := utils.Convert[func() (string, string)](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.CredentialsProvider = val
		return nil
	case "CredentialsProviderContext":
		val, err := utils.Convert[func(context.Context) (string, string, error)](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.CredentialsProviderContext = val
		return nil
	case "StreamingCredentialsProvider":
		val, err := utils.Convert[auth.StreamingCredentialsProvider](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.StreamingCredentialsProvider = val
		return nil
	case "DB":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DB = val
		return nil
	case "MaxRetries":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxRetries = val
		return nil
	case "MinRetryBackoff":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MinRetryBackoff = val
		return nil
	case "MaxRetryBackoff":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxRetryBackoff = val
		return nil
	case "DialTimeout":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DialTimeout = val
		return nil
	case "ReadTimeout":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ReadTimeout = val
		return nil
	case "WriteTimeout":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WriteTimeout = val
		return nil
	case "ContextTimeoutEnabled":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ContextTimeoutEnabled = val
		return nil
	case "ReadBufferSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ReadBufferSize = val
		return nil
	case "WriteBufferSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.WriteBufferSize = val
		return nil
	case "PoolFIFO":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PoolFIFO = val
		return nil
	case "PoolSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PoolSize = val
		return nil
	case "PoolTimeout":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PoolTimeout = val
		return nil
	case "MinIdleConns":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MinIdleConns = val
		return nil
	case "MaxIdleConns":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxIdleConns = val
		return nil
	case "MaxActiveConns":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MaxActiveConns = val
		return nil
	case "ConnMaxIdleTime":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ConnMaxIdleTime = val
		return nil
	case "ConnMaxLifetime":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ConnMaxLifetime = val
		return nil
	case "TLSConfig":
		val, err := utils.Convert[tls.Config](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		converted := new(tls.Config)
		*converted = val
		s.source.TLSConfig = converted
		return nil
	case "Limiter":
		val, err := utils.Convert[v9src.Limiter](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Limiter = val
		return nil
	case "DisableIndentity":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DisableIndentity = val
		return nil
	case "DisableIdentity":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DisableIdentity = val
		return nil
	case "IdentitySuffix":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IdentitySuffix = val
		return nil
	case "UnstableResp3":
		val, err := utils.Convert[bool](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.UnstableResp3 = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
