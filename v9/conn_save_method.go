package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnSaveMethod struct {
	source *v9src.Conn
}

func (h *ConnSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Save(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnSaveMethod) GetName() string            { return "save" }
func (h *ConnSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnSaveMethod) GetIsStatic() bool          { return true }
func (h *ConnSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
