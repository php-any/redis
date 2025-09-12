package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdUint64Method struct {
	source *v9src.IntCmd
}

func (h *IntCmdUint64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Uint64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *IntCmdUint64Method) GetName() string               { return "uint64" }
func (h *IntCmdUint64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdUint64Method) GetIsStatic() bool             { return true }
func (h *IntCmdUint64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdUint64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdUint64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }
