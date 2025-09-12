package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdNameMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *RankWithScoreCmdNameMethod) GetName() string               { return "name" }
func (h *RankWithScoreCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdNameMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
