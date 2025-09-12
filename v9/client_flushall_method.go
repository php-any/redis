package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFlushAllMethod struct {
	source *v9src.Client
}

func (h *ClientFlushAllMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushAll(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFlushAllMethod) GetName() string            { return "flushAll" }
func (h *ClientFlushAllMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFlushAllMethod) GetIsStatic() bool          { return true }
func (h *ClientFlushAllMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientFlushAllMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientFlushAllMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
