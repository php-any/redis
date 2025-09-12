package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsAllRunningScriptsMethod struct {
	source *v9src.FunctionStats
}

func (h *FunctionStatsAllRunningScriptsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.AllRunningScripts()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsAllRunningScriptsMethod) GetName() string { return "allRunningScripts" }
func (h *FunctionStatsAllRunningScriptsMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *FunctionStatsAllRunningScriptsMethod) GetIsStatic() bool          { return true }
func (h *FunctionStatsAllRunningScriptsMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *FunctionStatsAllRunningScriptsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *FunctionStatsAllRunningScriptsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
