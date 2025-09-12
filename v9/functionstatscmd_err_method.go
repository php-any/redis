package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdErrMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsCmdErrMethod) GetName() string               { return "err" }
func (h *FunctionStatsCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
