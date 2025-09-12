package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientClusterLinksMethod struct {
	source *v9src.Client
}

func (h *ClientClusterLinksMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterLinks(ctx.GoContext())
	return data.NewClassValue(NewClusterLinksCmdClassFrom(ret0), ctx), nil
}

func (h *ClientClusterLinksMethod) GetName() string            { return "clusterLinks" }
func (h *ClientClusterLinksMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientClusterLinksMethod) GetIsStatic() bool          { return true }
func (h *ClientClusterLinksMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientClusterLinksMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientClusterLinksMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
