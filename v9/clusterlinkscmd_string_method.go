package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdStringMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterLinksCmdStringMethod) GetName() string               { return "string" }
func (h *ClusterLinksCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
