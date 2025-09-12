package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdErrMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterShardsCmdErrMethod) GetName() string               { return "err" }
func (h *ClusterShardsCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
