package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnRandomKeyMethod struct {
	source *v9src.Conn
}

func (h *ConnRandomKeyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.RandomKey(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnRandomKeyMethod) GetName() string            { return "randomKey" }
func (h *ConnRandomKeyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnRandomKeyMethod) GetIsStatic() bool          { return true }
func (h *ConnRandomKeyMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnRandomKeyMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnRandomKeyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
