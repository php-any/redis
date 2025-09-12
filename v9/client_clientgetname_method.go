package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientGetNameMethod struct {
	source *v9src.Client
}

func (h *ClientClientGetNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientGetName(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientGetNameMethod) GetName() string            { return "clientGetName" }
func (h *ClientClientGetNameMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientGetNameMethod) GetIsStatic() bool          { return true }
func (h *ClientClientGetNameMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClientGetNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClientGetNameMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
