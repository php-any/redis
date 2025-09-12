package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnClusterLinksMethod struct {
	source *v9src.Conn
}

func (h *ConnClusterLinksMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterLinks(ctx.GoContext())
	return data.NewClassValue(NewClusterLinksCmdClassFrom(ret0), ctx), nil
}

func (h *ConnClusterLinksMethod) GetName() string            { return "clusterLinks" }
func (h *ConnClusterLinksMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnClusterLinksMethod) GetIsStatic() bool          { return true }
func (h *ConnClusterLinksMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnClusterLinksMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnClusterLinksMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
