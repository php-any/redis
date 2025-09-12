package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnPubSubNumPatMethod struct {
	source *v9src.Conn
}

func (h *ConnPubSubNumPatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.PubSubNumPat(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnPubSubNumPatMethod) GetName() string            { return "pubSubNumPat" }
func (h *ConnPubSubNumPatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnPubSubNumPatMethod) GetIsStatic() bool          { return true }
func (h *ConnPubSubNumPatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnPubSubNumPatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnPubSubNumPatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
