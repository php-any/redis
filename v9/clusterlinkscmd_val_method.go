package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdValMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterLinksCmdValMethod) GetName() string               { return "val" }
func (h *ClusterLinksCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdValMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
