package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerScriptKillMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerScriptKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ScriptKill(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerScriptKillMethod) GetName() string            { return "scriptKill" }
func (h *PipelinerScriptKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerScriptKillMethod) GetIsStatic() bool          { return true }
func (h *PipelinerScriptKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerScriptKillMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerScriptKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
