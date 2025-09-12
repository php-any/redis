package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdResultMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FunctionStatsCmdResultMethod) GetName() string               { return "result" }
func (h *FunctionStatsCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
