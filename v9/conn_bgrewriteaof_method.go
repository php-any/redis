package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnBgRewriteAOFMethod struct {
	source *v9src.Conn
}

func (h *ConnBgRewriteAOFMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.BgRewriteAOF(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnBgRewriteAOFMethod) GetName() string            { return "bgRewriteAOF" }
func (h *ConnBgRewriteAOFMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnBgRewriteAOFMethod) GetIsStatic() bool          { return true }
func (h *ConnBgRewriteAOFMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnBgRewriteAOFMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnBgRewriteAOFMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
