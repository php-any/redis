package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerRandomKeyMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerRandomKeyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.RandomKey(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerRandomKeyMethod) GetName() string            { return "randomKey" }
func (h *PipelinerRandomKeyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerRandomKeyMethod) GetIsStatic() bool          { return true }
func (h *PipelinerRandomKeyMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerRandomKeyMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerRandomKeyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
