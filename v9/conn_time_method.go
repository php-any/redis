package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTimeMethod struct {
	source *v9src.Conn
}

func (h *ConnTimeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Time(ctx.GoContext())
	return data.NewClassValue(NewTimeCmdClassFrom(ret0), ctx), nil
}

func (h *ConnTimeMethod) GetName() string            { return "time" }
func (h *ConnTimeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnTimeMethod) GetIsStatic() bool          { return true }
func (h *ConnTimeMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnTimeMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnTimeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
