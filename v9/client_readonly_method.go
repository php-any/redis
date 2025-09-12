package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientReadOnlyMethod struct {
	source *v9src.Client
}

func (h *ClientReadOnlyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ReadOnly(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientReadOnlyMethod) GetName() string            { return "readOnly" }
func (h *ClientReadOnlyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientReadOnlyMethod) GetIsStatic() bool          { return true }
func (h *ClientReadOnlyMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientReadOnlyMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientReadOnlyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
