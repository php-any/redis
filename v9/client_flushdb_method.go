package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFlushDBMethod struct {
	source *v9src.Client
}

func (h *ClientFlushDBMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushDB(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFlushDBMethod) GetName() string            { return "flushDB" }
func (h *ClientFlushDBMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFlushDBMethod) GetIsStatic() bool          { return true }
func (h *ClientFlushDBMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFlushDBMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFlushDBMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
