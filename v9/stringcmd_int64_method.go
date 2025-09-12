package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdInt64Method struct {
	source *v9src.StringCmd
}

func (h *StringCmdInt64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Int64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdInt64Method) GetName() string               { return "int64" }
func (h *StringCmdInt64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdInt64Method) GetIsStatic() bool             { return true }
func (h *StringCmdInt64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdInt64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdInt64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }
