package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnACLLogResetMethod struct {
	source *v9src.Conn
}

func (h *ConnACLLogResetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLLogReset(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnACLLogResetMethod) GetName() string            { return "aCLLogReset" }
func (h *ConnACLLogResetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnACLLogResetMethod) GetIsStatic() bool          { return true }
func (h *ConnACLLogResetMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnACLLogResetMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnACLLogResetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
