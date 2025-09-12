package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdUint64Method struct {
	source *v9src.StringCmd
}

func (h *StringCmdUint64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Uint64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdUint64Method) GetName() string               { return "uint64" }
func (h *StringCmdUint64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdUint64Method) GetIsStatic() bool             { return true }
func (h *StringCmdUint64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdUint64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdUint64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }
