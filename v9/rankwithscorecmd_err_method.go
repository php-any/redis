package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdErrMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *RankWithScoreCmdErrMethod) GetName() string               { return "err" }
func (h *RankWithScoreCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdErrMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
