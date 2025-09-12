package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClientListMethod struct {
	source *v9src.Client
}

func (h *ClientClientListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientList(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClientListMethod) GetName() string            { return "clientList" }
func (h *ClientClientListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClientListMethod) GetIsStatic() bool          { return true }
func (h *ClientClientListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClientListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClientListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
