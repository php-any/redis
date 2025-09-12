package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerACLLogResetMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerACLLogResetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ACLLogReset(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerACLLogResetMethod) GetName() string            { return "aCLLogReset" }
func (h *PipelinerACLLogResetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerACLLogResetMethod) GetIsStatic() bool          { return true }
func (h *PipelinerACLLogResetMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerACLLogResetMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerACLLogResetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
