package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientConfigRewriteMethod struct {
	source *v9src.Client
}

func (h *ClientConfigRewriteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ConfigRewrite(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientConfigRewriteMethod) GetName() string            { return "configRewrite" }
func (h *ClientConfigRewriteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientConfigRewriteMethod) GetIsStatic() bool          { return true }
func (h *ClientConfigRewriteMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientConfigRewriteMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientConfigRewriteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
