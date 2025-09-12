package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LimiterAllowMethod struct {
	source v9src.Limiter
}

func (h *LimiterAllowMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Allow()
	return data.NewAnyValue(ret0), nil
}

func (h *LimiterAllowMethod) GetName() string               { return "allow" }
func (h *LimiterAllowMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LimiterAllowMethod) GetIsStatic() bool             { return true }
func (h *LimiterAllowMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LimiterAllowMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LimiterAllowMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
