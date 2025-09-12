package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClientInfoMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClientInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientInfo(ctx.GoContext())
	return data.NewClassValue(NewClientInfoCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClientInfoMethod) GetName() string            { return "clientInfo" }
func (h *PipelinerClientInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClientInfoMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClientInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClientInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClientInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
