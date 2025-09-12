package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdBoolSliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdBoolSliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.BoolSlice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdBoolSliceMethod) GetName() string               { return "boolSlice" }
func (h *CmdBoolSliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdBoolSliceMethod) GetIsStatic() bool             { return true }
func (h *CmdBoolSliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdBoolSliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdBoolSliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
