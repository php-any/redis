package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnReadOnlyMethod struct {
	source *v9src.Conn
}

func (h *ConnReadOnlyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ReadOnly(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnReadOnlyMethod) GetName() string            { return "readOnly" }
func (h *ConnReadOnlyMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnReadOnlyMethod) GetIsStatic() bool          { return true }
func (h *ConnReadOnlyMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnReadOnlyMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnReadOnlyMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
