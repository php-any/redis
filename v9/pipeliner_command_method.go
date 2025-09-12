package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerCommandMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerCommandMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Command(ctx.GoContext())
	return data.NewClassValue(NewCommandsInfoCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerCommandMethod) GetName() string            { return "command" }
func (h *PipelinerCommandMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerCommandMethod) GetIsStatic() bool          { return true }
func (h *PipelinerCommandMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerCommandMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerCommandMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
