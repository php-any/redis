package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnConfigResetStatMethod struct {
	source *v9src.Conn
}

func (h *ConnConfigResetStatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ConfigResetStat(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnConfigResetStatMethod) GetName() string            { return "configResetStat" }
func (h *ConnConfigResetStatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnConfigResetStatMethod) GetIsStatic() bool          { return true }
func (h *ConnConfigResetStatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnConfigResetStatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnConfigResetStatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
