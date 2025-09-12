package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFlushDBMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFlushDBMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.FlushDB(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFlushDBMethod) GetName() string            { return "flushDB" }
func (h *PipelinerFlushDBMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFlushDBMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFlushDBMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerFlushDBMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerFlushDBMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
