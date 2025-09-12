package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdValMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *TimeCmdValMethod) GetName() string               { return "val" }
func (h *TimeCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdValMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
