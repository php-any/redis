package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdStringMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsCmdStringMethod) GetName() string               { return "string" }
func (h *FunctionStatsCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
