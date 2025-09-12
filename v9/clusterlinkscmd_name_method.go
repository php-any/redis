package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdNameMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterLinksCmdNameMethod) GetName() string               { return "name" }
func (h *ClusterLinksCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
