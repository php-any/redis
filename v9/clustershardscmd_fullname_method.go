package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterShardsCmdFullNameMethod struct {
	source *v9src.ClusterShardsCmd
}

func (h *ClusterShardsCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterShardsCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ClusterShardsCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterShardsCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ClusterShardsCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterShardsCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterShardsCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
