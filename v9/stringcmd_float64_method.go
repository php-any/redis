package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdFloat64Method struct {
	source *v9src.StringCmd
}

func (h *StringCmdFloat64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Float64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdFloat64Method) GetName() string               { return "float64" }
func (h *StringCmdFloat64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdFloat64Method) GetIsStatic() bool             { return true }
func (h *StringCmdFloat64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdFloat64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdFloat64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }
