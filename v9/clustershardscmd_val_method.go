package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdValMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterShardsCmdValMethod) GetName() string               { return "val" }
func (h *ClusterShardsCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdValMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
