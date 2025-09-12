package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientBgRewriteAOFMethod struct {
	source *v9src.Client
}

func (h *ClientBgRewriteAOFMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.BgRewriteAOF(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientBgRewriteAOFMethod) GetName() string            { return "bgRewriteAOF" }
func (h *ClientBgRewriteAOFMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientBgRewriteAOFMethod) GetIsStatic() bool          { return true }
func (h *ClientBgRewriteAOFMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientBgRewriteAOFMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientBgRewriteAOFMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
