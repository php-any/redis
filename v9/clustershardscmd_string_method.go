package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdStringMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterShardsCmdStringMethod) GetName() string               { return "string" }
func (h *ClusterShardsCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
