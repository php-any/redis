package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdValMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *RankWithScoreCmdValMethod) GetName() string               { return "val" }
func (h *RankWithScoreCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdValMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
