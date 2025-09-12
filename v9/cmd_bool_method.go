package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdBoolMethod struct {
	source *v9src.Cmd
}

func (h *CmdBoolMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Bool()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdBoolMethod) GetName() string               { return "bool" }
func (h *CmdBoolMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdBoolMethod) GetIsStatic() bool             { return true }
func (h *CmdBoolMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdBoolMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdBoolMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
