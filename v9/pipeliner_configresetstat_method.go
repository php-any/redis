package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerConfigResetStatMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerConfigResetStatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ConfigResetStat(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerConfigResetStatMethod) GetName() string            { return "configResetStat" }
func (h *PipelinerConfigResetStatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerConfigResetStatMethod) GetIsStatic() bool          { return true }
func (h *PipelinerConfigResetStatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerConfigResetStatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerConfigResetStatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
