package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdResultMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *RankWithScoreCmdResultMethod) GetName() string               { return "result" }
func (h *RankWithScoreCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdResultMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
