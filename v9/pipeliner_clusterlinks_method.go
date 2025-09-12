package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClusterLinksMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClusterLinksMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.ClusterLinks(ctx.GoContext())
	return data.NewClassValue(NewClusterLinksCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClusterLinksMethod) GetName() string            { return "clusterLinks" }
func (h *PipelinerClusterLinksMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClusterLinksMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClusterLinksMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerClusterLinksMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerClusterLinksMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
