package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdArgsMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterShardsCmdArgsMethod) GetName() string               { return "args" }
func (h *ClusterShardsCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
