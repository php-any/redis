package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerReadWriteMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerReadWriteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ReadWrite(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerReadWriteMethod) GetName() string            { return "readWrite" }
func (h *PipelinerReadWriteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerReadWriteMethod) GetIsStatic() bool          { return true }
func (h *PipelinerReadWriteMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerReadWriteMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerReadWriteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
