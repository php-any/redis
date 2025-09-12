package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClientGetNameMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClientGetNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClientGetName(ctx.GoContext())
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClientGetNameMethod) GetName() string            { return "clientGetName" }
func (h *PipelinerClientGetNameMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClientGetNameMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClientGetNameMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClientGetNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClientGetNameMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
