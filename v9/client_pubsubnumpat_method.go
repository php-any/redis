package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientPubSubNumPatMethod struct {
	source *v9src.Client
}

func (h *ClientPubSubNumPatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.PubSubNumPat(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ClientPubSubNumPatMethod) GetName() string            { return "pubSubNumPat" }
func (h *ClientPubSubNumPatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientPubSubNumPatMethod) GetIsStatic() bool          { return true }
func (h *ClientPubSubNumPatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientPubSubNumPatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientPubSubNumPatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
