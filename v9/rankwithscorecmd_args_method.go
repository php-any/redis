package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type RankWithScoreCmdArgsMethod struct {
	source *v9src.RankWithScoreCmd
}

func (h *RankWithScoreCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *RankWithScoreCmdArgsMethod) GetName() string               { return "args" }
func (h *RankWithScoreCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *RankWithScoreCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *RankWithScoreCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *RankWithScoreCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *RankWithScoreCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
