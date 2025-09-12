package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdValMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsCmdValMethod) GetName() string               { return "val" }
func (h *FunctionStatsCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdValMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
