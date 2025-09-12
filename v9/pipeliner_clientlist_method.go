package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClientListMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClientListMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientList(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClientListMethod) GetName() string            { return "clientList" }
func (h *PipelinerClientListMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClientListMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClientListMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClientListMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClientListMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
