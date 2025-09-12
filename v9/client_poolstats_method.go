package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientPoolStatsMethod struct {
	source *v9src.Client
}

func (h *ClientPoolStatsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.PoolStats()
	return data.NewClassValue(NewPoolStatsClassFrom(ret0), ctx), nil
}

func (h *ClientPoolStatsMethod) GetName() string               { return "poolStats" }
func (h *ClientPoolStatsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientPoolStatsMethod) GetIsStatic() bool             { return true }
func (h *ClientPoolStatsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientPoolStatsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientPoolStatsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
