package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsRunningMethod struct {
	source *v9src.FunctionStats
}

func (h *FunctionStatsRunningMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Running()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsRunningMethod) GetName() string               { return "running" }
func (h *FunctionStatsRunningMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsRunningMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsRunningMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsRunningMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsRunningMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
