package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnReadWriteMethod struct {
	source *v9src.Conn
}

func (h *ConnReadWriteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ReadWrite(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnReadWriteMethod) GetName() string            { return "readWrite" }
func (h *ConnReadWriteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnReadWriteMethod) GetIsStatic() bool          { return true }
func (h *ConnReadWriteMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnReadWriteMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnReadWriteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
