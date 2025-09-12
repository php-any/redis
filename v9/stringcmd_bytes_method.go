package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdBytesMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdBytesMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Bytes()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdBytesMethod) GetName() string               { return "bytes" }
func (h *StringCmdBytesMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdBytesMethod) GetIsStatic() bool             { return true }
func (h *StringCmdBytesMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdBytesMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdBytesMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
