package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdFloat64Method struct {
	source *v9src.Cmd
}

func (h *CmdFloat64Method) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Float64()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdFloat64Method) GetName() string               { return "float64" }
func (h *CmdFloat64Method) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdFloat64Method) GetIsStatic() bool             { return true }
func (h *CmdFloat64Method) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdFloat64Method) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdFloat64Method) GetReturnType() data.Types     { return data.NewBaseType("void") }
