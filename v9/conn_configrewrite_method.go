package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnConfigRewriteMethod struct {
	source *v9src.Conn
}

func (h *ConnConfigRewriteMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ConfigRewrite(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnConfigRewriteMethod) GetName() string            { return "configRewrite" }
func (h *ConnConfigRewriteMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnConfigRewriteMethod) GetIsStatic() bool          { return true }
func (h *ConnConfigRewriteMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnConfigRewriteMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnConfigRewriteMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
