package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientACLLogResetMethod struct {
	source *v9src.Client
}

func (h *ClientACLLogResetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLLogReset(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientACLLogResetMethod) GetName() string            { return "aCLLogReset" }
func (h *ClientACLLogResetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientACLLogResetMethod) GetIsStatic() bool          { return true }
func (h *ClientACLLogResetMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientACLLogResetMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientACLLogResetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
