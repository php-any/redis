package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerQuitMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerQuitMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Quit(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerQuitMethod) GetName() string            { return "quit" }
func (h *PipelinerQuitMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerQuitMethod) GetIsStatic() bool          { return true }
func (h *PipelinerQuitMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerQuitMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerQuitMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
