package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerConfigRewriteMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerConfigRewriteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ConfigRewrite(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerConfigRewriteMethod) GetName() string            { return "configRewrite" }
func (h *PipelinerConfigRewriteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerConfigRewriteMethod) GetIsStatic() bool          { return true }
func (h *PipelinerConfigRewriteMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerConfigRewriteMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerConfigRewriteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
