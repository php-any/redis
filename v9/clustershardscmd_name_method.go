package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdNameMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterShardsCmdNameMethod) GetName() string               { return "name" }
func (h *ClusterShardsCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
