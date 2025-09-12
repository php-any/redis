package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnScriptKillMethod struct {
	source *v9src.Conn
}

func (h *ConnScriptKillMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ScriptKill(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnScriptKillMethod) GetName() string            { return "scriptKill" }
func (h *ConnScriptKillMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnScriptKillMethod) GetIsStatic() bool          { return true }
func (h *ConnScriptKillMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnScriptKillMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnScriptKillMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
