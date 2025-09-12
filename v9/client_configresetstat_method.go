package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientConfigResetStatMethod struct {
	source *v9src.Client
}

func (h *ClientConfigResetStatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ConfigResetStat(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientConfigResetStatMethod) GetName() string            { return "configResetStat" }
func (h *ClientConfigResetStatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientConfigResetStatMethod) GetIsStatic() bool          { return true }
func (h *ClientConfigResetStatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientConfigResetStatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientConfigResetStatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
