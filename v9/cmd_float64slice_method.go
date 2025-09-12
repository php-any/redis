package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdFloat64SliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdFloat64SliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Float64Slice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdFloat64SliceMethod) GetName() string               { return "float64Slice" }
func (h *CmdFloat64SliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdFloat64SliceMethod) GetIsStatic() bool             { return true }
func (h *CmdFloat64SliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdFloat64SliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdFloat64SliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
