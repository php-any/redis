package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerBgRewriteAOFMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerBgRewriteAOFMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.BgRewriteAOF(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerBgRewriteAOFMethod) GetName() string            { return "bgRewriteAOF" }
func (h *PipelinerBgRewriteAOFMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerBgRewriteAOFMethod) GetIsStatic() bool          { return true }
func (h *PipelinerBgRewriteAOFMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerBgRewriteAOFMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerBgRewriteAOFMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
