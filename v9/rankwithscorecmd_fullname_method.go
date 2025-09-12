package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdFullNameMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *RankWithScoreCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *RankWithScoreCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
