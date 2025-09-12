package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsRunningScriptMethod struct {
	source *v9src.FunctionStats
}

func (h *FunctionStatsRunningScriptMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.RunningScript()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FunctionStatsRunningScriptMethod) GetName() string               { return "runningScript" }
func (h *FunctionStatsRunningScriptMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsRunningScriptMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsRunningScriptMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsRunningScriptMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsRunningScriptMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
