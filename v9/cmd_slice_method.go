package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdSliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdSliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Slice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdSliceMethod) GetName() string               { return "slice" }
func (h *CmdSliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdSliceMethod) GetIsStatic() bool             { return true }
func (h *CmdSliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdSliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdSliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
