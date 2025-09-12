package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientScriptKillMethod struct {
	source *v9src.Client
}

func (h *ClientScriptKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ScriptKill(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientScriptKillMethod) GetName() string            { return "scriptKill" }
func (h *ClientScriptKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientScriptKillMethod) GetIsStatic() bool          { return true }
func (h *ClientScriptKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientScriptKillMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientScriptKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
