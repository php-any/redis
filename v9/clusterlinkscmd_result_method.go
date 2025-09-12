package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdResultMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ClusterLinksCmdResultMethod) GetName() string               { return "result" }
func (h *ClusterLinksCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
