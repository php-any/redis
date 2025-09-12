package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnDBSizeMethod struct {
	source *v9src.Conn
}

func (h *ConnDBSizeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.DBSize(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnDBSizeMethod) GetName() string            { return "dBSize" }
func (h *ConnDBSizeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnDBSizeMethod) GetIsStatic() bool          { return true }
func (h *ConnDBSizeMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnDBSizeMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnDBSizeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
