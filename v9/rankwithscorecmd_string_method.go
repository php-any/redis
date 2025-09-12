package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdStringMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *RankWithScoreCmdStringMethod) GetName() string               { return "string" }
func (h *RankWithScoreCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdStringMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
