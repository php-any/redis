package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClientIDMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClientIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientID(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClientIDMethod) GetName() string            { return "clientID" }
func (h *PipelinerClientIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClientIDMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClientIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClientIDMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClientIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
