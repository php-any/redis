package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdNameMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsCmdNameMethod) GetName() string               { return "name" }
func (h *FunctionStatsCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
