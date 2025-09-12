package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientReadWriteMethod struct {
	source *v9src.Client
}

func (h *ClientReadWriteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ReadWrite(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientReadWriteMethod) GetName() string            { return "readWrite" }
func (h *ClientReadWriteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientReadWriteMethod) GetIsStatic() bool          { return true }
func (h *ClientReadWriteMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientReadWriteMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientReadWriteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
