package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdFullNameMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FunctionStatsCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
