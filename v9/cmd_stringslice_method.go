package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdStringSliceMethod struct {
	source *v9src.Cmd
}

func (h *CmdStringSliceMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.StringSlice()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdStringSliceMethod) GetName() string               { return "stringSlice" }
func (h *CmdStringSliceMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdStringSliceMethod) GetIsStatic() bool             { return true }
func (h *CmdStringSliceMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdStringSliceMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdStringSliceMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
