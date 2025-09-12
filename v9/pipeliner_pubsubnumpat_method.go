package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerPubSubNumPatMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerPubSubNumPatMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.PubSubNumPat(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerPubSubNumPatMethod) GetName() string            { return "pubSubNumPat" }
func (h *PipelinerPubSubNumPatMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerPubSubNumPatMethod) GetIsStatic() bool          { return true }
func (h *PipelinerPubSubNumPatMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerPubSubNumPatMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerPubSubNumPatMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
