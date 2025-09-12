package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClientGetNameMethod struct {
	source *v9src.Conn
}

func (h *ConnClientGetNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientGetName(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClientGetNameMethod) GetName() string            { return "clientGetName" }
func (h *ConnClientGetNameMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClientGetNameMethod) GetIsStatic() bool          { return true }
func (h *ConnClientGetNameMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClientGetNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClientGetNameMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
