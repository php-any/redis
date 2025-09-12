package v9

import (
	"errors"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

func NewClientInfoClass() data.ClassStmt {
	return &ClientInfoClass{
		source: nil,
	}
}

func NewClientInfoClassFrom(source *v9src.ClientInfo) data.ClassStmt {
	return &ClientInfoClass{
		source: source,
	}
}

type ClientInfoClass struct {
	node.Node
	source *v9src.ClientInfo
}

func (s *ClientInfoClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewClientInfoClassFrom(&v9src.ClientInfo{}), ctx.CreateBaseContext()), nil
}

func (s *ClientInfoClass) GetName() string         { return "redis\\ClientInfo" }
func (s *ClientInfoClass) GetExtend() *string      { return nil }
func (s *ClientInfoClass) GetImplements() []string { return nil }
func (s *ClientInfoClass) AsString() string        { return "ClientInfo{}" }
func (s *ClientInfoClass) GetSource() any          { return s.source }
func (s *ClientInfoClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	}
	return nil, false
}

func (s *ClientInfoClass) GetMethods() []data.Method {
	return []data.Method{}
}

func (s *ClientInfoClass) GetConstruct() data.Method { return nil }

func (s *ClientInfoClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	case "ID":
		return node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(s.source.ID)), true
	case "Addr":
		return node.NewProperty(nil, "Addr", "public", true, data.NewAnyValue(s.source.Addr)), true
	case "LAddr":
		return node.NewProperty(nil, "LAddr", "public", true, data.NewAnyValue(s.source.LAddr)), true
	case "FD":
		return node.NewProperty(nil, "FD", "public", true, data.NewAnyValue(s.source.FD)), true
	case "Name":
		return node.NewProperty(nil, "Name", "public", true, data.NewAnyValue(s.source.Name)), true
	case "Age":
		return node.NewProperty(nil, "Age", "public", true, data.NewAnyValue(s.source.Age)), true
	case "Idle":
		return node.NewProperty(nil, "Idle", "public", true, data.NewAnyValue(s.source.Idle)), true
	case "Flags":
		return node.NewProperty(nil, "Flags", "public", true, data.NewAnyValue(s.source.Flags)), true
	case "DB":
		return node.NewProperty(nil, "DB", "public", true, data.NewAnyValue(s.source.DB)), true
	case "Sub":
		return node.NewProperty(nil, "Sub", "public", true, data.NewAnyValue(s.source.Sub)), true
	case "PSub":
		return node.NewProperty(nil, "PSub", "public", true, data.NewAnyValue(s.source.PSub)), true
	case "SSub":
		return node.NewProperty(nil, "SSub", "public", true, data.NewAnyValue(s.source.SSub)), true
	case "Multi":
		return node.NewProperty(nil, "Multi", "public", true, data.NewAnyValue(s.source.Multi)), true
	case "Watch":
		return node.NewProperty(nil, "Watch", "public", true, data.NewAnyValue(s.source.Watch)), true
	case "QueryBuf":
		return node.NewProperty(nil, "QueryBuf", "public", true, data.NewAnyValue(s.source.QueryBuf)), true
	case "QueryBufFree":
		return node.NewProperty(nil, "QueryBufFree", "public", true, data.NewAnyValue(s.source.QueryBufFree)), true
	case "ArgvMem":
		return node.NewProperty(nil, "ArgvMem", "public", true, data.NewAnyValue(s.source.ArgvMem)), true
	case "MultiMem":
		return node.NewProperty(nil, "MultiMem", "public", true, data.NewAnyValue(s.source.MultiMem)), true
	case "BufferSize":
		return node.NewProperty(nil, "BufferSize", "public", true, data.NewAnyValue(s.source.BufferSize)), true
	case "BufferPeak":
		return node.NewProperty(nil, "BufferPeak", "public", true, data.NewAnyValue(s.source.BufferPeak)), true
	case "OutputBufferLength":
		return node.NewProperty(nil, "OutputBufferLength", "public", true, data.NewAnyValue(s.source.OutputBufferLength)), true
	case "OutputListLength":
		return node.NewProperty(nil, "OutputListLength", "public", true, data.NewAnyValue(s.source.OutputListLength)), true
	case "OutputMemory":
		return node.NewProperty(nil, "OutputMemory", "public", true, data.NewAnyValue(s.source.OutputMemory)), true
	case "TotalMemory":
		return node.NewProperty(nil, "TotalMemory", "public", true, data.NewAnyValue(s.source.TotalMemory)), true
	case "TotalNetIn":
		return node.NewProperty(nil, "TotalNetIn", "public", true, data.NewAnyValue(s.source.TotalNetIn)), true
	case "TotalNetOut":
		return node.NewProperty(nil, "TotalNetOut", "public", true, data.NewAnyValue(s.source.TotalNetOut)), true
	case "TotalCmds":
		return node.NewProperty(nil, "TotalCmds", "public", true, data.NewAnyValue(s.source.TotalCmds)), true
	case "IoThread":
		return node.NewProperty(nil, "IoThread", "public", true, data.NewAnyValue(s.source.IoThread)), true
	case "Events":
		return node.NewProperty(nil, "Events", "public", true, data.NewAnyValue(s.source.Events)), true
	case "LastCmd":
		return node.NewProperty(nil, "LastCmd", "public", true, data.NewAnyValue(s.source.LastCmd)), true
	case "User":
		return node.NewProperty(nil, "User", "public", true, data.NewAnyValue(s.source.User)), true
	case "Redir":
		return node.NewProperty(nil, "Redir", "public", true, data.NewAnyValue(s.source.Redir)), true
	case "Resp":
		return node.NewProperty(nil, "Resp", "public", true, data.NewAnyValue(s.source.Resp)), true
	case "LibName":
		return node.NewProperty(nil, "LibName", "public", true, data.NewAnyValue(s.source.LibName)), true
	case "LibVer":
		return node.NewProperty(nil, "LibVer", "public", true, data.NewAnyValue(s.source.LibVer)), true
	}
	return nil, false
}

func (s *ClientInfoClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{
		"ID":                 node.NewProperty(nil, "ID", "public", true, data.NewAnyValue(nil)),
		"Addr":               node.NewProperty(nil, "Addr", "public", true, data.NewAnyValue(nil)),
		"LAddr":              node.NewProperty(nil, "LAddr", "public", true, data.NewAnyValue(nil)),
		"FD":                 node.NewProperty(nil, "FD", "public", true, data.NewAnyValue(nil)),
		"Name":               node.NewProperty(nil, "Name", "public", true, data.NewAnyValue(nil)),
		"Age":                node.NewProperty(nil, "Age", "public", true, data.NewAnyValue(nil)),
		"Idle":               node.NewProperty(nil, "Idle", "public", true, data.NewAnyValue(nil)),
		"Flags":              node.NewProperty(nil, "Flags", "public", true, data.NewAnyValue(nil)),
		"DB":                 node.NewProperty(nil, "DB", "public", true, data.NewAnyValue(nil)),
		"Sub":                node.NewProperty(nil, "Sub", "public", true, data.NewAnyValue(nil)),
		"PSub":               node.NewProperty(nil, "PSub", "public", true, data.NewAnyValue(nil)),
		"SSub":               node.NewProperty(nil, "SSub", "public", true, data.NewAnyValue(nil)),
		"Multi":              node.NewProperty(nil, "Multi", "public", true, data.NewAnyValue(nil)),
		"Watch":              node.NewProperty(nil, "Watch", "public", true, data.NewAnyValue(nil)),
		"QueryBuf":           node.NewProperty(nil, "QueryBuf", "public", true, data.NewAnyValue(nil)),
		"QueryBufFree":       node.NewProperty(nil, "QueryBufFree", "public", true, data.NewAnyValue(nil)),
		"ArgvMem":            node.NewProperty(nil, "ArgvMem", "public", true, data.NewAnyValue(nil)),
		"MultiMem":           node.NewProperty(nil, "MultiMem", "public", true, data.NewAnyValue(nil)),
		"BufferSize":         node.NewProperty(nil, "BufferSize", "public", true, data.NewAnyValue(nil)),
		"BufferPeak":         node.NewProperty(nil, "BufferPeak", "public", true, data.NewAnyValue(nil)),
		"OutputBufferLength": node.NewProperty(nil, "OutputBufferLength", "public", true, data.NewAnyValue(nil)),
		"OutputListLength":   node.NewProperty(nil, "OutputListLength", "public", true, data.NewAnyValue(nil)),
		"OutputMemory":       node.NewProperty(nil, "OutputMemory", "public", true, data.NewAnyValue(nil)),
		"TotalMemory":        node.NewProperty(nil, "TotalMemory", "public", true, data.NewAnyValue(nil)),
		"TotalNetIn":         node.NewProperty(nil, "TotalNetIn", "public", true, data.NewAnyValue(nil)),
		"TotalNetOut":        node.NewProperty(nil, "TotalNetOut", "public", true, data.NewAnyValue(nil)),
		"TotalCmds":          node.NewProperty(nil, "TotalCmds", "public", true, data.NewAnyValue(nil)),
		"IoThread":           node.NewProperty(nil, "IoThread", "public", true, data.NewAnyValue(nil)),
		"Events":             node.NewProperty(nil, "Events", "public", true, data.NewAnyValue(nil)),
		"LastCmd":            node.NewProperty(nil, "LastCmd", "public", true, data.NewAnyValue(nil)),
		"User":               node.NewProperty(nil, "User", "public", true, data.NewAnyValue(nil)),
		"Redir":              node.NewProperty(nil, "Redir", "public", true, data.NewAnyValue(nil)),
		"Resp":               node.NewProperty(nil, "Resp", "public", true, data.NewAnyValue(nil)),
		"LibName":            node.NewProperty(nil, "LibName", "public", true, data.NewAnyValue(nil)),
		"LibVer":             node.NewProperty(nil, "LibVer", "public", true, data.NewAnyValue(nil)),
	}
}

func (s *ClientInfoClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	case "ID":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ID = val
		return nil
	case "Addr":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Addr = val
		return nil
	case "LAddr":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LAddr = val
		return nil
	case "FD":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.FD = val
		return nil
	case "Name":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Name = val
		return nil
	case "Age":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Age = val
		return nil
	case "Idle":
		val, err := utils.Convert[time.Duration](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Idle = val
		return nil
	case "Flags":
		val, err := utils.Convert[v9src.ClientFlags](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Flags = val
		return nil
	case "DB":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.DB = val
		return nil
	case "Sub":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Sub = val
		return nil
	case "PSub":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.PSub = val
		return nil
	case "SSub":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.SSub = val
		return nil
	case "Multi":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Multi = val
		return nil
	case "Watch":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Watch = val
		return nil
	case "QueryBuf":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.QueryBuf = val
		return nil
	case "QueryBufFree":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.QueryBufFree = val
		return nil
	case "ArgvMem":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.ArgvMem = val
		return nil
	case "MultiMem":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.MultiMem = val
		return nil
	case "BufferSize":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BufferSize = val
		return nil
	case "BufferPeak":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.BufferPeak = val
		return nil
	case "OutputBufferLength":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OutputBufferLength = val
		return nil
	case "OutputListLength":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OutputListLength = val
		return nil
	case "OutputMemory":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.OutputMemory = val
		return nil
	case "TotalMemory":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalMemory = val
		return nil
	case "TotalNetIn":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalNetIn = val
		return nil
	case "TotalNetOut":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalNetOut = val
		return nil
	case "TotalCmds":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.TotalCmds = val
		return nil
	case "IoThread":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.IoThread = val
		return nil
	case "Events":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Events = val
		return nil
	case "LastCmd":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LastCmd = val
		return nil
	case "User":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.User = val
		return nil
	case "Redir":
		val, err := utils.Convert[int64](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Redir = val
		return nil
	case "Resp":
		val, err := utils.Convert[int](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.Resp = val
		return nil
	case "LibName":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LibName = val
		return nil
	case "LibVer":
		val, err := utils.Convert[string](value)
		if err != nil {
			return data.NewErrorThrow(nil, err)
		}
		s.source.LibVer = val
		return nil
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
