package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClientListMethod struct {
	source *v9src.Conn
}

func (h *ConnClientListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientList(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientListMethod) GetName() string            { return "clientList" }
func (h *ConnClientListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientListMethod) GetIsStatic() bool          { return true }
func (h *ConnClientListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClientListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClientListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
