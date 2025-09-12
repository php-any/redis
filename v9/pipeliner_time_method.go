package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTimeMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTimeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Time(ctx.GoContext())
	return data.NewClassValue(NewTimeCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTimeMethod) GetName() string            { return "time" }
func (h *PipelinerTimeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTimeMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTimeMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerTimeMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerTimeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
